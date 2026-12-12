package csms

import (
	"bytes"
	"chargegrid/internal/auth"
	"chargegrid/internal/ocpp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"math"
	"time"
)

// Read integer Wh and W from the most recent sample. Unknown units must not silently be billed as Wh.
func readMeter(p M) (*int64, int) {
	values, _ := p["meterValue"].([]any)
	if len(values) == 0 {
		return nil, 0
	}
	mv, _ := values[len(values)-1].(M)
	ss, _ := mv["sampledValue"].([]any)
	var wh *int64
	w := 0
	for _, raw := range ss {
		a, _ := raw.(M)
		unit := ocpp.Obj(a, "unitOfMeasure")
		u := ocpp.Str(unit, "unit")
		x, _ := a["value"].(float64)
		x *= math.Pow10(ocpp.Num(unit, "multiplier"))
		if u == "kWh" || u == "kW" {
			x *= 1000
		}
		if x < 0 || x > 1e12 || math.IsNaN(x) {
			continue
		}
		switch ocpp.Str(a, "measurand") {
		case "Energy.Active.Import.Register", "":
			if u == "" || u == "Wh" || u == "kWh" {
				n := int64(math.Round(x))
				wh = &n
			}
		case "Power.Active.Import":
			if (u == "W" || u == "kW") && x < 1e8 {
				w = int(math.Round(x))
			}
		}
	}
	return wh, w
}
func (s *Server) meter(ctx context.Context, tx pgx.Tx, id string, ev int, at time.Time, wh *int64, w int) error {
	var cap int
	e := tx.QueryRow(ctx, `UPDATE evses SET meter_wh=coalesce($3,meter_wh),power_w=$4,sample_at=$5 WHERE station=$1 AND evse=$2 AND (sample_at IS NULL OR sample_at<=$5) RETURNING coalesce(applied_w,max_w)`, id, ev, wh, w, at).Scan(&cap)
	if errors.Is(e, pgx.ErrNoRows) {
		return nil
	}
	if e != nil {
		return e
	}
	if e = storeTelemetry(ctx, tx, id, ev, at, wh, w); e != nil {
		return e
	}
	if w > cap {
		s.Stats.limit.Add(1)
		return incident(ctx, tx, id, ev, "POWER_LIMIT_EXCEEDED", "Measured power exceeds the applied profile")
	}
	return nil
}

// Fast path appends a contiguous reading. A gap causes full ordered reconstruction on late arrival.
func (s *Server) transaction(ctx context.Context, tx pgx.Tx, station string, p M) error {
	ev := ocpp.Num(ocpp.Obj(p, "evse"), "id")
	id := ocpp.Str(ocpp.Obj(p, "transactionInfo"), "transactionId")
	seq := ocpp.Num(p, "seqNo")
	kind := ocpp.Str(p, "eventType")
	at, err := time.Parse(time.RFC3339Nano, ocpp.Str(p, "timestamp"))
	if err != nil || ev < 1 || seq < 0 || id == "" {
		return errors.New("invalid transaction")
	}
	wh, w := readMeter(p)
	if kind == "Ended" {
		w = 0
	}
	body, _ := json.Marshal(p)
	hash := auth.Digest(string(body))
	_, err = tx.Exec(ctx, `INSERT INTO sessions(station,id,evse,status,tariff,driver) SELECT $1,$2,$3,'Incomplete',s.tariff,'DEMO' FROM sites s JOIN stations t ON t.site=s.id WHERE t.id=$1 ON CONFLICT(station,id) DO NOTHING`, station, id, ev)
	if err != nil {
		return err
	}
	var oldSeq, oldEV, tariff int
	var oldWh, first *int64
	var oldEnergy int64
	var prev string
	var start, stop *time.Time
	err = tx.QueryRow(ctx, `SELECT evse,last_seq,first_wh,last_wh,status,started,ended,tariff,energy_wh FROM sessions WHERE station=$1 AND id=$2 FOR UPDATE`, station, id).Scan(&oldEV, &oldSeq, &first, &oldWh, &prev, &start, &stop, &tariff, &oldEnergy)
	if err != nil {
		return err
	}
	if ev != oldEV {
		return incident(ctx, tx, station, ev, "METER_ANOMALY", "Transaction changed EVSE")
	}
	r, err := tx.Exec(ctx, `INSERT INTO transaction_events VALUES($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT DO NOTHING`, station, id, seq, kind, at, wh, w, hash)
	if err != nil {
		return err
	}
	if r.RowsAffected() == 0 {
		var prior []byte
		if err = tx.QueryRow(ctx, "SELECT digest FROM transaction_events WHERE station=$1 AND id=$2 AND seq=$3", station, id, seq).Scan(&prior); err != nil {
			return err
		}
		s.Stats.duplicate.Add(1)
		if !bytes.Equal(prior, hash) {
			return incident(ctx, tx, station, ev, "EVENT_CONFLICT", "Sequence reused with different data • "+id)
		}
		return nil
	}
	if rid := ocpp.Num(p, "reservationId"); rid > 0 && seq == 0 && kind == "Started" && ocpp.Str(ocpp.Obj(p, "idToken"), "idToken") == fmt.Sprintf("BOOK-%d", rid) {
		var owner string
		err = tx.QueryRow(ctx, "UPDATE reservations SET status='Used' WHERE id=$1 AND station=$2 AND evse=$3 AND status IN ('Confirmed','Expired') AND starts<=$4 AND ends>=$4 RETURNING owner_email", rid, station, ev, at).Scan(&owner)
		if err == nil {
			_, err = tx.Exec(ctx, "UPDATE sessions SET driver=$3 WHERE station=$1 AND id=$2", station, id, owner)
			if err != nil {
				return err
			}
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
	}
	if prev == "Ended" {
		return incident(ctx, tx, station, ev, "EVENT_CONFLICT", "Event received after final bill • "+id)
	}
	reason := ""
	last := wh
	lastSeq := seq
	if seq == oldSeq+1 && prev != "Incomplete" && oldWh != nil && wh != nil && *wh >= *oldWh && kind != "Started" {
		if kind == "Ended" {
			stop = &at
		}
	} else {
		rows, e := tx.Query(ctx, "SELECT seq,kind,occurred,meter,watts FROM transaction_events WHERE station=$1 AND id=$2 ORDER BY seq", station, id)
		if e != nil {
			return e
		}
		var idx int
		var previous *int64
		var lastTime time.Time
		start = nil
		stop = nil
		first = nil
		for rows.Next() {
			var k string
			var t time.Time
			if e = rows.Scan(&lastSeq, &k, &t, &last, &w); e != nil {
				rows.Close()
				return e
			}
			if lastSeq != idx {
				reason = "EVENT_SEQUENCE_GAP"
			} else if reason == "" {
				if last == nil || (previous != nil && *previous > *last) {
					reason = "METER_ANOMALY"
				} else if (idx == 0) != (k == "Started") || stop != nil || t.Before(lastTime) {
					reason = "TRANSACTION_INCOMPLETE"
				}
			}
			if k == "Started" && lastSeq == 0 {
				start = &t
				first = last
			}
			if k == "Ended" {
				stop = &t
			}
			previous = last
			lastTime = t
			idx++
		}
		if e = rows.Err(); e != nil {
			return e
		}
	}
	status := "Charging"
	energy := oldEnergy
	if reason != "" {
		status = "Incomplete"
		if err = incident(ctx, tx, station, ev, reason, id+" requires reconciliation"); err != nil {
			return err
		}
	} else {
		energy = *last - *first
		if stop != nil {
			status = "Ended"
			w = 0
		} else if w == 0 {
			status = "Suspended"
		}
		if energy > oldEnergy {
			_, err = tx.Exec(ctx, `INSERT INTO hourly VALUES($1,date_trunc('hour',$2::timestamptz),$3) ON CONFLICT(station,bucket) DO UPDATE SET wh=hourly.wh+excluded.wh`, station, at, energy-oldEnergy)
			if err != nil {
				return err
			}
		}
	}
	_, err = tx.Exec(ctx, `UPDATE sessions SET status=$3,started=$4,ended=$5,first_wh=$6,last_wh=$7,last_seq=$8,energy_wh=$9,reason=$10 WHERE station=$1 AND id=$2`, station, id, status, start, stop, first, last, lastSeq, energy, reason)
	if err != nil {
		return err
	}
	if status == "Ended" {
		cost := (energy*int64(tariff) + 500) / 1000
		r, err = tx.Exec(ctx, "INSERT INTO billing(station,id,cost) VALUES($1,$2,$3) ON CONFLICT DO NOTHING", station, id, cost)
		if err != nil {
			return err
		}
		if r.RowsAffected() == 1 {
			if err = emit(ctx, tx, "billing", station, M{"transactionId": id, "costIDR": cost, "energyWh": energy}); err != nil {
				return err
			}
		}
	}
	if err = s.meter(ctx, tx, station, ev, at, wh, w); err != nil {
		return err
	}
	return emit(ctx, tx, "transaction", station, M{"transactionId": id, "sequenceNumber": seq, "evseId": ev, "eventType": kind, "occurredAt": at, "meterWh": wh, "powerW": w, "offlineReplay": p["offline"], "state": status})
}
