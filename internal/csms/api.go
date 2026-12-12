package csms

import (
	"chargegrid/internal/auth"
	"chargegrid/internal/storage/sqlc"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"log"
	"net"
	"net/http"
	"slices"
	"strings"
	"time"
)

type endpoint func(http.ResponseWriter, *http.Request, auth.User)

func (s *Server) protect(fn endpoint) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		raw := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if raw == "" {
			if c, e := r.Cookie("cg_token"); e == nil {
				raw = c.Value
			}
		}
		u, e := auth.Parse(raw, s.Key)
		if e != nil {
			fail(w, 401, "Sign in again")
			return
		}
		if r.Method != "GET" && !s.allowAPI(r.Context(),"u:"+u.Org+":"+u.Email, 3000) {
			fail(w, 429, "Too many actions")
			return
		}
		if site := r.URL.Query().Get("site"); site != "" && u.Site != "" && site != u.Site {
			fail(w, 403, "Outside site scope")
			return
		}
		fn(w, r, u)
	}
}
func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("X-Frame-Options", "DENY")
			if strings.HasPrefix(r.URL.Path, "/api/") {
				w.Header().Set("Cache-Control", "no-store")
				if r.Method != "GET" && (!strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") || r.Header.Get("Sec-Fetch-Site") == "cross-site") {
					fail(w, 403, "JSON from same origin required")
					return
				}
				r.Body = http.MaxBytesReader(w, r.Body, 65536)
			}
			next.ServeHTTP(w, r)
		})
	})
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if s.DB.Ping(r.Context()) != nil {
			fail(w, 503, "Database unavailable")
			return
		}
		send(w, 200, M{"ok": true})
	})
	r.Get("/metrics", s.metrics)
	if s.Role == "all" || s.Role == "gateway" {
		r.Get("/ocpp/{id}", s.gateway)
	}
	if s.Role == "gateway" || s.Role == "worker" {
		return r
	}
	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/auth/info", func(w http.ResponseWriter, r *http.Request) { send(w, 200, M{"demo": s.Demo}) })
		r.Post("/auth/login", s.login)
		r.Post("/auth/logout", func(w http.ResponseWriter, r *http.Request) {
			http.SetCookie(w, &http.Cookie{Name: "cg_token", Path: "/", MaxAge: -1, HttpOnly: true})
			send(w, 200, M{"ok": true})
		})
		r.Get("/me", s.protect(func(w http.ResponseWriter, r *http.Request, u auth.User) { send(w, 200, u) }))
		r.Get("/events/stream", s.protect(s.stream))
 r.Post("/energy-targets",s.protect(s.energyTarget))
 r.Post("/billing-corrections",s.protect(s.billingCorrection))
		r.Get("/sites/{id}/charging-policy", s.protect(s.chargingPolicy))
		r.Post("/sites/{id}/charging-policy", s.protect(s.chargingPolicy))
		for _, p := range []string{"sites", "sites/{id}/power", "stations", "stations/{id}", "stations/{id}/telemetry", "sessions", "sessions/{id}", "commands", "commands/{id}", "reservations", "incidents", "incidents/{id}/actions", "billing", "billing-discrepancies", "billing-adjustments", "energy-targets", "audit-logs", "events", "analytics", "members"} {
			r.Get("/"+p, s.protect(s.read))
		}
		for _, p := range []string{"sites", "stations", "stations/{id}/commands", "sites/{id}/charging-plan", "reservations", "simulation", "members"} {
			r.Post("/"+p, s.protect(s.write))
		}
		r.Delete("/reservations/{id}", s.protect(s.write))
		r.Patch("/incidents/{id}", s.protect(s.write))
	})
	r.Handle("/*", http.FileServer(http.Dir(s.WebDir)))
	return r
}
func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var p struct{ Email, Password string }
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	if json.NewDecoder(r.Body).Decode(&p) != nil || !s.allowAPI(r.Context(),"login:"+ip, 30) {
		fail(w, 429, "Please try again later")
		return
	}
	row, e := sqlc.New(s.DB).LookupUser(r.Context(), strings.ToLower(p.Email))
	u := auth.User{Email: row.Email, Name: row.Name, Org: row.Org, Role: row.Role, Site: row.Scope}
	if e != nil || !auth.Match(row.Password, p.Password) {
		fail(w, 401, "Invalid email or password")
		return
	}
	tok, e := u.Sign(s.Key)
	if e != nil {
		fail(w, 500, "Cannot create session")
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "cg_token", Value: tok, Path: "/", MaxAge: 3600, HttpOnly: true, Secure: r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https", SameSite: http.SameSiteStrictMode})
	send(w, 200, M{"user": u, "token": tok})
}

// The SSE payload is an invalidation signal only. No cross-tenant data is broadcast.
func (s *Server) stream(w http.ResponseWriter, r *http.Request, u auth.User) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("X-Accel-Buffering", "no")
	t := time.NewTicker(2 * time.Second)
	defer t.Stop()
	for time.Now().Before(u.ExpiresAt.Time) {
		if _, e := fmt.Fprintf(w, "data: %d\n\n", time.Now().Unix()); e != nil {
			return
		}
		w.(http.Flusher).Flush()
		select {
		case <-r.Context().Done():
			return
		case <-t.C:
		}
	}
}
func allowed(u auth.User, roles ...string) bool {
	return u.Role == "Admin" || slices.Contains(roles, u.Role)
}
func scope(u auth.User, r *http.Request) string {
	if u.Site != "" {
		return u.Site
	}
	return r.URL.Query().Get("site")
}
func (s *Server) read(w http.ResponseWriter, r *http.Request, u auth.User) {
	part := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/v1/"), "/")
	kind := part[0]
	id := chi.URLParam(r, "id")
	site := scope(u, r)
	if kind == "sites" && id != "" {
		if u.Site != "" && u.Site != id {
			fail(w, 403, "Outside site scope")
			return
		}
		site = id
	}
	base := `WITH loc AS (SELECT * FROM sites WHERE org=$1 AND ($2='' OR id=$2)), fleet AS (SELECT t.id,t.site,t.vendor,t.serial,t.model,t.firmware,t.online,t.last_seen,l.name site_name,l.city FROM stations t JOIN loc l ON t.site=l.id) `
	args := []any{u.Org, site}
	q := ""
	single := false
	bind := func(v any) string { args = append(args, v); return fmt.Sprintf("$%d", len(args)) }
	filter := ""
	if id != "" && kind != "sites" {
		filter = bind(id)
	}
	switch kind {
	case "sites":
		q = `SELECT l.*,count(DISTINCT f.id) stations,count(DISTINCT f.id) FILTER(WHERE online) connected,coalesce(sum(e.power_w) FILTER(WHERE online),0) watts FROM loc l LEFT JOIN fleet f ON f.site=l.id LEFT JOIN evses e ON e.station=f.id GROUP BY l.id,l.org,l.city,l.name,l.capacity_w,l.tariff ORDER BY l.name`
		if id != "" {
			single = true
		}
	case "stations":
		if len(part) > 2 {
			q = "SELECT x.* FROM inbox x JOIN fleet f ON x.station=f.id WHERE x.station=" + filter + " AND action IN ('TransactionEvent','MeterValues') ORDER BY x.id DESC LIMIT 100"
			break
		}
		q = `SELECT f.*,coalesce((SELECT json_agg(json_build_object('evse',e.evse,'max_w',max_w,'applied_w',applied_w,'power_w',power_w,'meter_wh',meter_wh,'sample_at',sample_at,'kind',c.kind,'status',c.status,'connector',c.connector,'session',a.id) ORDER BY e.evse) FROM evses e JOIN connectors c USING(station,evse) LEFT JOIN LATERAL(SELECT id FROM sessions WHERE station=e.station AND evse=e.evse AND ended IS NULL AND status!='Ended' ORDER BY started DESC LIMIT 1)a ON true WHERE e.station=f.id),'[]') units FROM fleet f`
		if id != "" {
			q += " WHERE f.id=" + filter
			single = true
		}
		q += " ORDER BY f.id"
	case "sessions", "billing":
		q = `SELECT x.*,f.online,f.site_name,f.site,e.power_w,b.cost,b.issued FROM sessions x JOIN fleet f ON x.station=f.id JOIN evses e ON e.station=x.station AND e.evse=x.evse LEFT JOIN billing b ON b.station=x.station AND b.id=x.id WHERE true`
		if kind == "billing" {
			if !allowed(u, "Finance", "Operator", "Manager") {
				deny(w)
				return
			}
			q += " AND (b.id IS NOT NULL OR x.status='Incomplete')"
		}
		if id != "" {
			q += " AND x.id=" + filter
			single = true
		}
		if u.Role == "Driver" {
			q += " AND x.driver=" + bind(u.Email)
		}
		if r.URL.Query().Get("live") == "1" {
			q += " AND x.ended IS NULL AND x.status!='Ended'"
		}
		q += " ORDER BY x.ended IS NULL DESC,coalesce(x.ended,x.started) DESC LIMIT 3000"
	case "energy-targets":
 if !allowed(u,"Operator","Manager"){deny(w);return}
 q="SELECT x.*,s.energy_wh,greatest(x.target_wh-s.energy_wh,0) remaining_wh FROM energy_targets x JOIN fleet f ON f.id=x.station JOIN sessions s ON s.station=x.station AND s.id=x.id ORDER BY x.updated DESC LIMIT 500"
 case "billing-adjustments":
 if !allowed(u,"Finance","Operator","Manager"){deny(w);return}
 q="SELECT x.*,f.site_name FROM billing_adjustments x JOIN fleet f ON f.id=x.station ORDER BY x.created DESC LIMIT 500"
 case "billing-discrepancies":
		if !allowed(u, "Finance", "Operator", "Manager") { deny(w); return }
		q = "SELECT x.*,f.site_name,f.site FROM billing_discrepancies x JOIN fleet f ON f.id=x.station ORDER BY x.station,x.id LIMIT 500"
	case "reservations":
		q = "SELECT x.*,f.site_name FROM reservations x JOIN fleet f ON f.id=x.station"
		if u.Role == "Driver" {
			q += " WHERE x.owner_email=" + bind(u.Email)
		}
		q += " ORDER BY x.id DESC LIMIT 500"
	case "incidents":
		q = "SELECT x.*,f.site_name,f.online FROM incidents x JOIN fleet f ON x.station=f.id ORDER BY (x.status='Resolved'),x.updated DESC LIMIT 500"
		if id != "" {
			q = "SELECT a.* FROM incident_actions a JOIN incidents x ON x.id=a.incident JOIN fleet f ON f.id=x.station WHERE a.incident=" + filter + " ORDER BY at DESC"
		}
	case "events", "commands":
		if !allowed(u, "Operator", "Manager", "Technician") {
			deny(w)
			return
		}
		if kind == "events" {
			q = "SELECT x.* FROM inbox x JOIN fleet f ON f.id=x.station WHERE true"
		} else {
			q = "SELECT x.* FROM commands x JOIN fleet f ON f.id=x.station WHERE true"
		}
		if id != "" {
			q += " AND x.id=" + filter
			single = true
		}
		if sid := r.URL.Query().Get("station"); sid != "" {
			q += " AND x.station=" + bind(sid)
		}
		if a := r.URL.Query().Get("action"); a != "" {
			q += " AND x.action=" + bind(a)
		}
		q += " ORDER BY x.at DESC LIMIT 150"
		if kind == "commands" {
			q = strings.Replace(q, "x.at DESC", "x.created DESC", 1)
		}
	case "audit-logs":
		if !allowed(u, "Operator", "Manager") {
			deny(w)
			return
		}
		q = "SELECT * FROM audit WHERE org=$1 AND ($2='' OR site=$2) ORDER BY id DESC LIMIT 250"
	case "members":
		if !allowed(u) {
			deny(w)
			return
		}
		q = "SELECT email,name,role,site FROM users WHERE org=$1 AND ($2='' OR site=$2) ORDER BY name"
	case "analytics":
		q = `SELECT date_trunc('hour',h.bucket) at_hour, sum(h.wh) wh FROM hourly h JOIN fleet f ON f.id=h.station WHERE h.bucket>=date_trunc('hour',now())-interval '14 days' GROUP BY 1 ORDER BY 1`
	}
	if u.Role == "Driver" && !slices.Contains([]string{"sites", "stations", "reservations", "sessions"}, kind) || u.Role == "Driver" && len(part) > 2 {
		deny(w)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	var body json.RawMessage
	if single {
		q = "SELECT row_to_json(z) FROM (" + q + ")z LIMIT 1"
	} else {
		q = "SELECT coalesce(json_agg(z),'[]') FROM (" + q + ")z"
	}
	e := s.DB.QueryRow(ctx, base+q, args...).Scan(&body)
	if errors.Is(e, pgx.ErrNoRows) {
		fail(w, 404, "Not found")
		return
	}
	if e != nil {
		log.Println("read", kind, e)
		fail(w, 500, "Could not load data")
		return
	}
	send(w, 200, body)
}
func deny(w http.ResponseWriter) { fail(w, 403, "Your role does not allow this action") }
