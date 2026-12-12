package csms

import (
	"chargegrid/internal/auth"
	"chargegrid/internal/ocpp"
	"chargegrid/internal/storage/sqlc"
	"context"
	"crypto/hmac"
	"encoding/json"
	"errors"
	"github.com/coder/websocket"
	"github.com/go-chi/chi/v5"
	"log"
	"net/http"
	"slices"
	"time"
 "go.opentelemetry.io/otel"
 "go.opentelemetry.io/otel/attribute"
 "go.opentelemetry.io/otel/codes"
)

func (s *Server) gateway(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	user, pw, ok := r.BasicAuth()
	ctx := r.Context()
	stored, lookupErr := sqlc.New(s.DB).DeviceCredential(ctx, id)
	if !ok || id != user || lookupErr != nil || !hmac.Equal(auth.Digest(pw), stored) {
		fail(w, 401, "Invalid device")
		return
	}
	if !slices.Contains(r.Header.Values("Sec-Websocket-Protocol"), ocpp.Protocol) {
		fail(w, 400, "Expected ocpp2.0.1")
		return
	}
	c, e := websocket.Accept(w, r, &websocket.AcceptOptions{Subprotocols: []string{ocpp.Protocol}})
	if e != nil {
		return
	}
	defer c.CloseNow()
	c.SetReadLimit(65536)
	a := &peer{conn: c}
	e = s.DB.QueryRow(ctx, "UPDATE stations SET generation=generation+1,online=false,gateway_owner=$2,lease_until=now()+interval '90 seconds' WHERE id=$1 AND credential=$3 RETURNING generation", id, s.Owner,auth.Digest(pw)).Scan(&a.gen)
	if e != nil {
		return
	}
	s.mu.Lock()
	old := s.peers[id]
	if old != nil && old.gen > a.gen {
		s.mu.Unlock()
		return
	}
	s.peers[id] = a
	s.mu.Unlock()
	if old != nil {
		old.conn.CloseNow()
	}
	if a.gen > 1 {
		s.Stats.reconnect.Add(1)
	}
	defer func() {
		s.mu.Lock()
		if s.peers[id] == a {
			delete(s.peers, id)
		}
		s.mu.Unlock()
		bg, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		tx, err := s.DB.Begin(bg)
		if err != nil {
			return
		}
		defer tx.Rollback(bg)
		var drops int
		if tx.QueryRow(bg, `UPDATE stations SET online=false,gateway_owner=NULL,lease_until=NULL,drops=CASE WHEN disconnected>now()-interval '5 minutes' THEN drops+1 ELSE 1 END,disconnected=now() WHERE id=$1 AND generation=$2 AND gateway_owner=$3 AND online RETURNING drops`, id, a.gen, s.Owner).Scan(&drops) == nil {
			incident(bg, tx, id, 0, "DEVICE_OFFLINE", "Connection lost. Last samples may be stale.")
			if drops >= 3 {
				incident(bg, tx, id, 0, "REPEATED_DISCONNECTION", "Multiple disconnects within five minutes")
			}
			tx.Commit(bg)
		}
	}()
	boot := false
	for {
		read, cancel := context.WithTimeout(ctx, 70*time.Second)
		typ, b, err := c.Read(read)
		cancel()
		if err != nil || typ != websocket.MessageText || !s.allow("d"+id, 1500) {
			return
		}
		f, err := ocpp.Decode(b)
		if err != nil {
			if f.ID == "" {
				return
			}
			ocpp.Write(ctx, c, ocpp.Error(f.ID, err.Error()))
			continue
		}
		if !boot && (f.Type != 2 || f.Action != "BootNotification") {
			ocpp.Write(ctx, c, ocpp.Error(f.ID, "SecurityError"))
			continue
		}
		if f.Type != 2 {
			if err = s.reply(ctx, id, a.gen, f); err != nil {
				if errors.Is(err, errSuperseded) {
					return
				}
				log.Println("response:", err)
			}
			continue
		}
		switch f.Action {
		case "BootNotification", "Heartbeat", "TransactionEvent", "MeterValues", "StatusNotification", "Authorize", "NotifyEvent":
		default:
			ocpp.Write(ctx, c, ocpp.Error(f.ID, "NotSupported"))
			continue
		}
		t := time.Now()
		eventCtx,span:=otel.Tracer("voltmesh.ocpp").Start(ctx,"ocpp.ingest")
 span.SetAttributes(attribute.String("ocpp.action",f.Action))
 out, err := s.ingest(eventCtx, id, a.gen, f)
 if err!=nil{span.SetStatus(codes.Error,"ingest failed")};span.End()
		s.Stats.received.Add(1)
		s.Stats.duration.Add(time.Since(t).Nanoseconds())
		if err != nil {
			log.Println("ingest", id, f.Action, err)
			if errors.Is(err, errSuperseded) {
				return
			}
			ocpp.Write(ctx, c, ocpp.Error(f.ID, "InternalError"))
			continue
		}
		if ocpp.Write(ctx, c, []any{3, f.ID, out}) != nil {
			return
		}
		if f.Action == "BootNotification" {
			boot = true
		}
	}
}

var errSuperseded = errors.New("superseded connection")

func (s *Server) ingest(ctx context.Context, id string, gen int64, f ocpp.Frame) (M, error) {
	tx, e := s.DB.Begin(ctx)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback(ctx)
	r, e := tx.Exec(ctx, "UPDATE stations SET last_seen=now(),online=true,lease_until=now()+interval '90 seconds' WHERE id=$1 AND generation=$2 AND gateway_owner=$3 AND lease_until>now()", id, gen, s.Owner)
	if e != nil {
		return nil, e
	}
	if r.RowsAffected() != 1 {
		return nil, errSuperseded
	}
	p := f.Payload
	out := M{}
	switch f.Action {
	case "BootNotification":
		out = M{"status": "Accepted", "interval": 30, "currentTime": ocpp.Now()}
	case "Heartbeat":
		out = M{"currentTime": ocpp.Now()}
	case "Authorize":
		st := "Invalid"
		if ocpp.Str(ocpp.Obj(p, "idToken"), "idToken") == "DEMO" {
			st = "Accepted"
		}
		out = M{"idTokenInfo": M{"status": st}}
	}
	r, e = tx.Exec(ctx, "INSERT INTO inbox(station,correlation,action,payload) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING", id, f.ID, f.Action, p)
	if e != nil {
		return nil, e
	}
	if r.RowsAffected() == 0 {
		s.Stats.duplicate.Add(1)
		var same bool
		if e = tx.QueryRow(ctx, "SELECT action=$3 AND payload=$4::jsonb FROM inbox WHERE station=$1 AND correlation=$2", id, f.ID, f.Action, p).Scan(&same); e != nil {
			return nil, e
		}
		if !same {
			if e = incident(ctx, tx, id, 0, "EVENT_CONFLICT", "Reused call ID with changed payload"); e != nil {
				return nil, e
			}
		}
		return out, tx.Commit(ctx)
	}
	ev := ocpp.Num(p, "evseId")
	topic := "station"
	switch f.Action {
	case "TransactionEvent":
		e = s.transaction(ctx, tx, id, p)
	case "MeterValues":
		topic = "telemetry"
		wh, w := readMeter(p)
		at, _ := time.Parse(time.RFC3339Nano, ocpp.Str(ocpp.First(p, "meterValue"), "timestamp"))
		e = s.meter(ctx, tx, id, ev, at, wh, w)
	case "StatusNotification":
		st := ocpp.Str(p, "connectorStatus")
		at, _ := time.Parse(time.RFC3339Nano, ocpp.Str(p, "timestamp"))
		r, e = tx.Exec(ctx, `UPDATE connectors SET status=$4,updated=$5 WHERE station=$1 AND evse=$2 AND connector=$3 AND (updated IS NULL OR updated<=$5)`, id, ev, ocpp.Num(p, "connectorId"), st, at)
		if e == nil && r.RowsAffected() == 1 && st == "Faulted" {
			e = incident(ctx, tx, id, ev, "CONNECTOR_FAULT", "Connector reported a fault")
		}
	case "NotifyEvent":
		e = incident(ctx, tx, id, ev, "DEVICE_EVENT", "Device diagnostics received")
	}
	if e == nil && f.Action != "TransactionEvent" {
		e = emit(ctx, tx, topic, id, M{"eventType": f.Action, "correlationId": f.ID, "evseId": ev, "payload": p})
	}
	if e != nil {
		return nil, e
	}
	return out, tx.Commit(ctx)
}
func (s *Server) reply(ctx context.Context, id string, gen int64, f ocpp.Frame) error {
 ctx,span:=otel.Tracer("voltmesh.ocpp").Start(ctx,"ocpp.reply");defer span.End()
	tx, e := s.DB.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	// Lock the station before commands to serialize ownership changes.
	result, e := tx.Exec(ctx, `UPDATE stations SET lease_until=now()+interval '90 seconds',last_seen=now() WHERE id=$1 AND generation=$2 AND gateway_owner=$3 AND online AND lease_until>now()`, id, gen, s.Owner)
	if e != nil {
		return e
	}
	if result.RowsAffected() != 1 {
		return errSuperseded
	}
	var action string
	var ev int
	var rid *int
	var p M
	e = tx.QueryRow(ctx, `SELECT action,evse,reservation,payload FROM commands c JOIN stations s ON s.id=c.station WHERE c.id=$1 AND station=$2 AND s.generation=$3 AND c.sent_generation=$3 AND c.status='Sent' AND c.expires>now() FOR UPDATE OF c`, f.ID, id, gen).Scan(&action, &ev, &rid, &p)
	if e != nil {
		return e
	}
	ok := f.Type == 3 && ocpp.Check(action+"Response", f.Payload) == nil && ocpp.Str(f.Payload, "status") == "Accepted"
	state := "Rejected"
	if ok {
		state = "Accepted"
	}
	_, e = tx.Exec(ctx, "UPDATE commands SET status=$2,response=$3 WHERE id=$1", f.ID, state, f.Payload)
	if e != nil {
		return e
	}
	if rid != nil {
		rs := "Rejected"
		if action == "CancelReservation" {
			rs = "Confirmed"
			if ok {
				rs = "Cancelled"
			}
		} else if ok {
			rs = "Confirmed"
		}
		_, e = tx.Exec(ctx, "UPDATE reservations SET status=$2 WHERE id=$1 AND status IN ('Pending','Cancelling')", *rid, rs)
		if e == nil {
			e = emit(ctx, tx, "reservation", id, M{"id": *rid, "status": rs})
		}
	}
	if ok && (action == "SetChargingProfile" || action == "ClearChargingProfile") {
		var watts *int
		if action == "SetChargingProfile" {
			v := ocpp.Num(ocpp.First(ocpp.First(ocpp.Obj(p, "chargingProfile"), "chargingSchedule"), "chargingSchedulePeriod"), "limit")
			watts = &v
		}
		_, e = tx.Exec(ctx, "UPDATE evses SET applied_w=$3,applied_generation=$4 WHERE station=$1 AND evse=$2", id, ev, watts,gen)
	}
	if e != nil {
		return e
	}
	if e = emit(ctx, tx, "command", id, M{"commandId": f.ID, "action": action, "status": state}); e != nil {
		return e
	}
	return tx.Commit(ctx)
}
func (s *Server) dispatch(ctx context.Context) {
	// Claim only commands for this gateway's currently leased stations. The generation
	// is recorded before network I/O; ambiguous sends are not replayed automatically.
	rows, e := s.DB.Query(ctx, `WITH candidates AS (
 SELECT c.id,t.generation FROM commands c JOIN stations t ON t.id=c.station
 WHERE c.status='Queued' AND t.online AND t.gateway_owner=$1 AND t.lease_until>now() AND c.expires>now()
 ORDER BY c.created LIMIT 200 FOR UPDATE OF c SKIP LOCKED)
 UPDATE commands c SET status='Sent',sent_generation=k.generation FROM candidates k WHERE c.id=k.id
 RETURNING c.station,c.id,c.action,c.payload,c.sent_generation`, s.Owner)
	if e != nil {
		log.Println("claim commands", e)
		return
	}
	type pending struct {
		sid, id, action string
		payload         json.RawMessage
		gen             int64
	}
	var batch []pending
	for rows.Next() {
		var p pending
		if e = rows.Scan(&p.sid, &p.id, &p.action, &p.payload, &p.gen); e != nil {
			rows.Close()
			log.Println(e)
			return
		}
		batch = append(batch, p)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		log.Println(e)
		return
	}
	for _, p := range batch {
		s.mu.RLock()
		c := s.peers[p.sid]
		s.mu.RUnlock()
		if c == nil || c.gen != p.gen {
			continue
		}
		// Recheck the database fence immediately before sending. A remote device cannot
		// atomically participate in this check; a network-ambiguous send times out.
		var valid bool
		e = s.DB.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM stations t JOIN commands c ON c.station=t.id WHERE t.id=$1 AND t.gateway_owner=$2 AND t.generation=$3 AND t.lease_until>now() AND t.online AND c.id=$4 AND c.status='Sent' AND c.expires>now())`, p.sid, s.Owner, p.gen, p.id).Scan(&valid)
		if e != nil || !valid {
			continue
		}
		if e = ocpp.Write(ctx, c.conn, []any{2, p.id, p.action, p.payload}); e != nil {
			log.Println("dispatch", e)
		}
	}
}
