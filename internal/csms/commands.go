package csms

import (
	"chargegrid/internal/auth"
	"chargegrid/internal/ocpp"
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"log"
	"time"
 "go.opentelemetry.io/otel"
)

func queue(ctx context.Context, tx pgx.Tx, station string, ev int, action string, p M, rid *int) (string, error) {
	if e := ocpp.Check(action+"Request", p); e != nil {
		return "", e
	}
	id := auth.ID()
	_, e := tx.Exec(ctx, "INSERT INTO commands(id,station,evse,action,payload,reservation) VALUES($1,$2,$3,$4,$5,$6)", id, station, ev, action, p, rid)
	return id, e
}
func reserveNow(ctx context.Context, tx pgx.Tx, station string, ev, id int, ends time.Time) error {
	_, e := queue(ctx, tx, station, ev, "ReserveNow", M{"id": id, "evseId": ev, "expiryDateTime": ends.UTC().Format(time.RFC3339Nano), "idToken": M{"type": "Central", "idToken": fmt.Sprintf("BOOK-%d", id)}}, &id)
	return e
}
func profile(ev, w int) M {
	return M{"evseId": ev, "chargingProfile": M{"id": ev, "stackLevel": 0, "chargingProfilePurpose": "TxDefaultProfile", "chargingProfileKind": "Absolute", "chargingSchedule": []M{{"id": ev, "startSchedule": ocpp.Now(), "chargingRateUnit": "W", "chargingSchedulePeriod": []M{{"startPeriod": 0, "limit": w}}}}}}
}
func (s *Server) worker(ctx context.Context) {
	t := time.NewTicker(300 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if e := s.expire(ctx); e != nil {
				log.Println("scheduler", e)
			}
		}
	}
}
func (s *Server) dispatchLoop(ctx context.Context) {
	t := time.NewTicker(300 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.dispatch(ctx)
 case parent:=<-s.dispatchWake:
  wake,cancel:=context.WithTimeout(parent,5*time.Second)
  wake,span:=otel.Tracer("voltmesh.gateway").Start(wake,"dispatch.wake")
  s.dispatch(wake)
  span.End();cancel()
		}
	}
}
func (s *Server) expire(ctx context.Context) error {
	tx, e := s.DB.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	// Expire crashed gateways without disturbing healthy owners.
	if _, e = tx.Exec(ctx, `UPDATE stations SET online=false, gateway_owner=NULL, lease_until=NULL, generation=generation+1, disconnected=now() WHERE gateway_owner IS NOT NULL AND lease_until<=now()`); e != nil {
		return e
	}
	if _, e = tx.Exec(ctx, "UPDATE reservations SET status='Expired' WHERE ends<=now() AND status IN ('Scheduled','Pending','Confirmed','Cancelling')"); e != nil {
		return e
	}
	for i := 0; i < 50; i++ {
		var id, ev int
		var station string
		var ends time.Time
		e = tx.QueryRow(ctx, "UPDATE reservations SET status='Pending' WHERE id=(SELECT id FROM reservations WHERE status='Scheduled' AND starts<=now() ORDER BY starts LIMIT 1 FOR UPDATE SKIP LOCKED) RETURNING id,station,evse,ends").Scan(&id, &station, &ev, &ends)
		if errors.Is(e, pgx.ErrNoRows) {
			break
		}
		if e != nil {
			return e
		}
		if e = reserveNow(ctx, tx, station, ev, id, ends); e != nil {
			return e
		}
	}
	for i := 0; i < 100; i++ {
		var st, action string
		var ev int
		var rid *int
		e = tx.QueryRow(ctx, "UPDATE commands SET status='Timeout' WHERE id=(SELECT id FROM commands WHERE status IN ('Queued','Sent') AND expires<=now() LIMIT 1 FOR UPDATE SKIP LOCKED) RETURNING station,evse,action,reservation").Scan(&st, &ev, &action, &rid)
		if errors.Is(e, pgx.ErrNoRows) {
			break
		}
		if e != nil {
			return e
		}
		s.Stats.timeout.Add(1)
		if rid != nil {
			_, e = tx.Exec(ctx, "UPDATE reservations SET status=CASE WHEN status='Cancelling' THEN 'Confirmed' ELSE 'Timeout' END WHERE id=$1 AND status IN ('Cancelling','Pending')", *rid)
			if e != nil {
				return e
			}
		}
		if e = incident(ctx, tx, st, ev, "COMMAND_TIMEOUT", action+" timed out. Verify device state."); e != nil {
			return e
		}
	}
	return tx.Commit(ctx)
}
