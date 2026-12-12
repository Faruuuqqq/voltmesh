package csms

import (
 "context"
 "log"
 "time"

 "github.com/jackc/pgx/v5"
)

// storeTelemetry keeps a raw observation and its hourly rollup atomic.
// The retention horizon is also the admission horizon, preventing a replay
// of a pruned sample from incrementing an existing rollup a second time.
func storeTelemetry(ctx context.Context, tx pgx.Tx, station string, evse int, at time.Time, wh *int64, watts int) error {
 _, err := tx.Exec(ctx, `WITH fresh AS (
 INSERT INTO telemetry_samples(station,evse,sample_at,meter_wh,power_w)
 SELECT $1,$2,$3::timestamptz,$4,$5 WHERE $3::timestamptz>=now()-interval '30 days' AND $3::timestamptz<=now()+interval '5 minutes'
 ON CONFLICT DO NOTHING RETURNING station,evse,sample_at,power_w
 )
 INSERT INTO telemetry_hourly(station,evse,bucket,sample_count,sum_power_w,min_power_w,max_power_w)
 SELECT station,evse,date_trunc('hour',sample_at,'UTC'),1,power_w,power_w,power_w FROM fresh
 ON CONFLICT(station,evse,bucket) DO UPDATE SET
 sample_count=telemetry_hourly.sample_count+1,
 sum_power_w=telemetry_hourly.sum_power_w+excluded.sum_power_w,
 min_power_w=least(telemetry_hourly.min_power_w,excluded.min_power_w),
 max_power_w=greatest(telemetry_hourly.max_power_w,excluded.max_power_w)`,station,evse,at,wh,watts)
 return err
}

// MaintainTelemetry deletes bounded batches; transaction events and billing are never pruned.
func (s *Server) MaintainTelemetry(ctx context.Context) {
 ticker := time.NewTicker(10*time.Minute)
 defer ticker.Stop()
 for {
  if err := s.pruneTelemetry(ctx); err != nil && ctx.Err()==nil { log.Println("telemetry retention",err) }
  select { case <-ctx.Done(): return; case <-ticker.C: }
 }
}
func (s *Server) pruneTelemetry(ctx context.Context) error {
 for i:=0;i<20;i++ {
  result,err:=s.DB.Exec(ctx,`WITH expired AS (
    SELECT station,evse,sample_at FROM telemetry_samples WHERE sample_at<now()-interval '30 days'
    ORDER BY sample_at LIMIT 5000 FOR UPDATE SKIP LOCKED
   ) DELETE FROM telemetry_samples t USING expired e
    WHERE (t.station,t.evse,t.sample_at)=(e.station,e.evse,e.sample_at)`)
  if err!=nil {return err}
  if result.RowsAffected()<5000 {return nil}
 }
 return nil
}
