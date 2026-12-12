package csms

import (
	"chargegrid/internal/auth"
	"chargegrid/internal/coordination"
	"chargegrid/internal/ocpp"
	"chargegrid/internal/storage/sqlc"
	"context"
	"encoding/json"
	"fmt"
	"github.com/coder/websocket"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
 "go.opentelemetry.io/otel/propagation"
)

type M = ocpp.Map
type peer struct {
	conn *websocket.Conn
	gen  int64
}
type Stats struct{ received, duplicate, conflict, timeout, reconnect, limit, duration atomic.Int64 }
type Server struct {
	DB                     *pgxpool.Pool
	Limiter *coordination.Limiter
	RedisFallback atomic.Int64
 RequireSessions bool
 SecureCookies bool
 AutoSimulation bool
 RPCFailures atomic.Int64
 RPCSuccess atomic.Int64
 RPCWakes atomic.Int64
 NotifyDispatch func(context.Context)
 dispatchWake chan context.Context
	Key                    []byte
	SimURL, SimKey, WebDir string
	Demo                   bool
	Role, Owner            string
	Stats                  Stats
	mu                     sync.RWMutex
	peers                  map[string]*peer
	rates                  map[string]*counter
}
type counter struct {
	until time.Time
	n     int
}

func New(db *pgxpool.Pool) *Server {
	return &Server{DB: db, Role: "all", Owner: auth.ID(), dispatchWake: make(chan context.Context,1), peers: map[string]*peer{}, rates: map[string]*counter{}}
}
// WakeDispatch coalesces wakeups and never bypasses database fencing.
func (s *Server) WakeDispatch(ctx context.Context){
 s.RPCWakes.Add(1)
 select{case s.dispatchWake<-context.WithoutCancel(ctx):default:}
}
func (s *Server) allow(key string, max int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := time.Now()
	v := s.rates[key]
	if v == nil || t.After(v.until) {
		if len(s.rates) > 20000 {
			for k, x := range s.rates {
				if t.After(x.until) {
					delete(s.rates, k)
				}
			}
		}
		v = &counter{t.Add(time.Minute), 0}
		s.rates[key] = v
	}
	v.n++
	return v.n <= max
}
// allowAPI shares limits across API replicas; availability takes precedence during
// Redis failure in the local demo. Per-process limits still apply in fallback.
func (s *Server) allowAPI(ctx context.Context, key string,max int) bool {
 if s.Limiter!=nil {
  ok,err:=s.Limiter.Allow(ctx,key,max,time.Minute)
  if err==nil {return ok}
  s.RedisFallback.Add(1)
 }
 return s.allow(key,max)
}
func send(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, status int, msg string) { send(w, status, M{"error": msg}) }
func emit(ctx context.Context, tx pgx.Tx, kind, station string, p M) error {
	p["stationId"] = station
	p["schemaVersion"] = 1
	carrier:=propagation.MapCarrier{}
 propagation.TraceContext{}.Inject(ctx,carrier)
 _, e := tx.Exec(ctx, "INSERT INTO outbox(topic,key,payload,traceparent,tracestate) VALUES($1,$2,$3,$4,$5)", "charging."+kind+".events", station, p,carrier.Get("traceparent"),carrier.Get("tracestate"))
	return e
}
func audit(ctx context.Context, tx pgx.Tx, u auth.User, site, act, target string) error {
	_, e := tx.Exec(ctx, "INSERT INTO audit(org,site,actor,action,target) VALUES($1,$2,$3,$4,$5)", u.Org, site, u.Email, act, target)
	return e
}
func incident(ctx context.Context, tx pgx.Tx, id string, ev int, kind, detail string) error {
	_, e := tx.Exec(ctx, `INSERT INTO incidents(station,evse,kind,detail) VALUES($1,$2,$3,$4)
 ON CONFLICT(station,evse,kind) WHERE status!='Resolved' DO UPDATE SET hits=incidents.hits+1,updated=now(),detail=excluded.detail`, id, ev, kind, detail)
	if e != nil {
		return e
	}
	return emit(ctx, tx, "incident", id, M{"kind": kind, "evseId": ev, "detail": detail})
}
func (s *Server) metrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	ctx := r.Context()
	q := sqlc.New(s.DB)
	online, _ := q.OnlineCount(ctx)
	pending, _ := q.OutboxPending(ctx)
	m := &s.Stats
	var projected int64
	s.DB.QueryRow(ctx, "SELECT coalesce(sum(total),0)::bigint FROM topic_counts").Scan(&projected)
	fmt.Fprintf(w, "chargegrid_projected_events_total %d\n", projected)
	fmt.Fprintf(w, "voltmesh_redis_rate_limit_fallback_total %d\n", s.RedisFallback.Load())
 fmt.Fprintf(w,"voltmesh_dispatch_rpc_failures_total %d\nvoltmesh_dispatch_rpc_wakes_total %d\n",s.RPCFailures.Load(),s.RPCWakes.Load())
 fmt.Fprintf(w,"voltmesh_dispatch_rpc_success_total %d\n",s.RPCSuccess.Load())
	s.mu.RLock()
	local := len(s.peers)
	s.mu.RUnlock()
	fmt.Fprintf(w, "chargegrid_local_connections %d\n", local)

	fmt.Fprintf(w, `chargegrid_connected_stations %d
chargegrid_outbox_pending %d
chargegrid_events_received_total %d
chargegrid_duplicate_events_total %d
chargegrid_command_timeouts_total %d
chargegrid_reservation_conflicts_total %d
chargegrid_reconnects_total %d
chargegrid_power_limit_violations_total %d
chargegrid_event_processing_duration_seconds_sum %f
chargegrid_event_processing_duration_seconds_count %d
`, online, pending, m.received.Load(), m.duplicate.Load(), m.timeout.Load(), m.conflict.Load(), m.reconnect.Load(), m.limit.Load(), float64(m.duration.Load())/1e9, m.received.Load())
}

// Run starts only the background responsibilities assigned to this process.
func (s *Server) Run(ctx context.Context) {
	if s.Role == "all" || s.Role == "worker" {
		go s.worker(ctx)
		go s.MaintainTelemetry(ctx)
		go s.runPolicies(ctx)
 go s.cleanupSessions(ctx)
	}
	if s.Role == "all" || s.Role == "gateway" {
		go s.dispatchLoop(ctx)
	}
}
