package csms

import (
	"bytes"
	"chargegrid/internal/auth"
	"chargegrid/internal/smartcharging"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"log"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
 "go.opentelemetry.io/otel"
)

type chargingPreference struct {
	Station  string    `json:"station"`
	EVSE     int       `json:"evse"`
	Priority int       `json:"priority"`
	Deadline time.Time `json:"deadline"`
	RemainingWh *int64 `json:"remainingWh"`
}
type input struct {
	PreviewOnly bool `json:"previewOnly"`
	Strategy                                                                                      string               `json:"strategy"`
	PeakW                                                                                         int                  `json:"peakW"`
	Preferences                                                                                   []chargingPreference `json:"preferences"`
	Station, Action, Status, Note, Site, Name, City, Email, Role, Password, Vendor, Model, Serial string
	EVSE, Minutes, CapacityW, MaxW, Tariff, Percent, Reservation                                  int
	Starts, Ends                                                                                  time.Time
}

var validID = regexp.MustCompile("^[A-Z0-9-]{2,32}$")

func (s *Server) write(w http.ResponseWriter, r *http.Request, u auth.User) {
	ctx,span := otel.Tracer("voltmesh.api").Start(r.Context(),"api.write")
 defer span.End()
	kind := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/v1/"), "/")[0]
	id := chi.URLParam(r, "id")
	var a input
	if r.Method != "DELETE" && json.NewDecoder(r.Body).Decode(&a) != nil {
		fail(w, 400, "Check request fields")
		return
	}
	tx, e := s.DB.Begin(ctx)
	if e != nil {
		fail(w, 503, "Database unavailable")
		return
	}
	defer tx.Rollback(ctx)
	site := u.Site
	target := id
	act := kind
	status := 202
	out := M{}
	bad := func(msg string) { fail(w, 400, msg) }
	dbErr := func(err error) {
		var p *pgconn.PgError
		if errors.As(err, &p) && (p.Code == "23505" || p.Code == "23P01") {
			s.Stats.conflict.Add(1)
			fail(w, 409, "Already exists or time slot overlaps")
			return
		}
		log.Println("write", kind, err)
		fail(w, 409, "Action could not be completed")
	}
	switch kind {
	case "stations", "reservations":
		if !allowed(u, "Operator", "Manager", "Driver") {
			deny(w)
			return
		}
		if kind == "stations" && u.Role == "Driver" && !(a.Action == "RequestStopTransaction" || a.Action == "RequestStartTransaction" && a.Reservation > 0) {
			deny(w)
			return
		}
		if kind == "stations" && id == "" {
			if !allowed(u) {
				deny(w)
				return
			}
			if !validID.MatchString(a.Station) || a.MaxW < 1000 || a.MaxW > 500000 || a.Serial == "" || a.Model == "" || a.Vendor == "" {
				bad("Use an uppercase ID, serial, vendor, model and valid power")
				return
			}
			var verified string
			if tx.QueryRow(ctx, "SELECT id FROM sites WHERE org=$1 AND id=$2", u.Org, a.Site).Scan(&verified) != nil {
				deny(w)
				return
			}
			secret := auth.ID()
			target = a.Station
			site = verified
			status = 201
			_, e = tx.Exec(ctx, "INSERT INTO stations(id,site,serial,vendor,model,credential) VALUES($1,$2,$3,$4,$5,$6)", target, site, a.Serial, a.Vendor, a.Model, auth.Digest(secret))
			if e == nil {
				_, e = tx.Exec(ctx, "INSERT INTO evses(station,evse,max_w) VALUES($1,1,$2)", target, a.MaxW)
			}
			if e == nil {
				_, e = tx.Exec(ctx, "INSERT INTO connectors(station,evse,connector,kind) VALUES($1,1,1,'CCS2')", target)
			}
			out = M{"id": target, "credential": secret}
			break
		}
		if kind == "reservations" && r.Method == "DELETE" {
			var owner, st, station string
			var rid, ev int
			e = tx.QueryRow(ctx, `SELECT x.id,x.station,x.evse,x.owner_email,x.status,l.id FROM reservations x JOIN stations t ON t.id=x.station JOIN sites l ON l.id=t.site WHERE x.id=$1 AND l.org=$2 AND ($3='' OR l.id=$3) FOR UPDATE OF x`, id, u.Org, u.Site).Scan(&rid, &station, &ev, &owner, &st, &site)
			if e != nil || u.Role == "Driver" && owner != u.Email {
				deny(w)
				return
			}
			act = "CancelReservation"
			rs := "Cancelled"
			if st == "Confirmed" {
				rs = "Cancelling"
				out["command"], e = queue(ctx, tx, station, ev, act, M{"reservationId": rid}, &rid)
			} else if st != "Scheduled" {
				fail(w, 409, "Only scheduled or confirmed bookings can be cancelled")
				return
			}
			if e == nil {
				_, e = tx.Exec(ctx, "UPDATE reservations SET status=$2 WHERE id=$1", rid, rs)
			}
			out["status"] = rs
			break
		}
		if kind == "stations" {
			a.Station = id
   if a.Action=="ClearChargingProfile" || a.Action=="Reset"{
    var lockedSite string
    if tx.QueryRow(ctx,`SELECT l.id FROM stations t JOIN sites l ON l.id=t.site WHERE t.id=$1 AND l.org=$2 AND ($3=\'\' OR l.id=$3) FOR UPDATE OF l`,id,u.Org,u.Site).Scan(&lockedSite)!=nil{deny(w);return}
    var automatic bool
    if tx.QueryRow(ctx,`SELECT EXISTS(SELECT 1 FROM charging_policies WHERE site=$1 AND enabled AND auto_dispatch) OR EXISTS(SELECT 1 FROM commands c JOIN stations t ON t.id=c.station WHERE t.site=$1 AND c.auto_profile AND c.status IN (\'Queued\',\'Sent\'))`,lockedSite).Scan(&automatic)!=nil || automatic{fail(w,409,"Automatic profiles must be disabled and settled first");return}
   }
		}
		target = fmt.Sprintf("%s · EVSE %d", a.Station, a.EVSE)
		var online bool
		var conn string
		e = tx.QueryRow(ctx, `SELECT t.site,t.online,c.status FROM stations t JOIN sites l ON t.site=l.id JOIN evses v ON v.station=t.id JOIN connectors c USING(station,evse) WHERE t.id=$1 AND v.evse=$2 AND l.org=$3 AND ($4='' OR l.id=$4) FOR UPDATE OF v`, a.Station, a.EVSE, u.Org, u.Site).Scan(&site, &online, &conn)
		if e != nil {
			deny(w)
			return
		}
		if kind == "reservations" {
			act = "ReserveNow"
			key := r.Header.Get("Idempotency-Key")
			if key == "" || len(key) > 120 {
				bad("Idempotency-Key required")
				return
			}
			var existing int
			var old, oldSt string
			var oe int
			if tx.QueryRow(ctx, "SELECT id,status,station,evse FROM reservations WHERE owner_email=$1 AND idem=$2", u.Email, key).Scan(&existing, &old, &oldSt, &oe) == nil {
				if oldSt != a.Station || oe != a.EVSE {
					fail(w, 409, "Key reused for a different resource")
					return
				}
				send(w, 200, M{"id": existing, "status": old})
				return
			}
			now := time.Now().UTC()
			if a.Starts.IsZero() {
				a.Starts = now
			}
			if a.Ends.IsZero() {
				a.Ends = a.Starts.Add(time.Duration(a.Minutes) * time.Minute)
			}
			if a.Starts.Before(now.Add(-time.Minute)) || a.Ends.Sub(a.Starts) < time.Minute || a.Ends.Sub(a.Starts) > 24*time.Hour || a.Ends.Before(now) {
				bad("Choose a future time and duration of 1–1440 minutes")
				return
			}
			st := "Scheduled"
			if !a.Starts.After(now) {
				st = "Pending"
				if !online || conn != "Available" {
					fail(w, 409, "EVSE is not available")
					return
				}
			}
			var rid int
			e = tx.QueryRow(ctx, "INSERT INTO reservations(station,evse,starts,ends,status,owner_email,idem) VALUES($1,$2,$3,$4,$5,$6,$7) RETURNING id", a.Station, a.EVSE, a.Starts, a.Ends, st, u.Email, key).Scan(&rid)
			if e == nil && st == "Pending" {
				e = reserveNow(ctx, tx, a.Station, a.EVSE, rid, a.Ends)
			}
			out = M{"id": rid, "status": st}
			if e == nil {
				e = emit(ctx, tx, "reservation", a.Station, M{"id": rid, "status": st})
			}
		} else {
			if !online {
				fail(w, 409, "Station is offline")
				return
			}
			act = a.Action
			p := M{}
			switch act {
			case "RequestStartTransaction":
				if a.Reservation > 0 {
					var owner string
					if tx.QueryRow(ctx, "SELECT owner_email FROM reservations WHERE id=$1 AND station=$2 AND evse=$3 AND status='Confirmed' AND ends>now() FOR UPDATE", a.Reservation, id, a.EVSE).Scan(&owner) != nil || owner != u.Email {
						deny(w)
						return
					}
					p = M{"evseId": a.EVSE, "remoteStartId": a.Reservation, "idToken": M{"type": "Central", "idToken": fmt.Sprintf("BOOK-%d", a.Reservation)}}
					break
				}
				var blocked bool
				e = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM reservations WHERE station=$1 AND evse=$2 AND status IN ('Pending','Confirmed','Cancelling') AND ends>now())", id, a.EVSE).Scan(&blocked)
				if e != nil || blocked || conn != "Available" {
					fail(w, 409, "EVSE is busy")
					return
				}
				p = M{"evseId": a.EVSE, "remoteStartId": time.Now().UnixMilli() % 2147483647, "idToken": M{"type": "Central", "idToken": "DEMO"}}
			case "RequestStopTransaction":
				var tid string
				if tx.QueryRow(ctx, "SELECT id FROM sessions WHERE station=$1 AND evse=$2 AND ended IS NULL AND ($3!='Driver' OR driver=$4) ORDER BY started DESC LIMIT 1", id, a.EVSE, u.Role, u.Email).Scan(&tid) != nil {
					fail(w, 409, "No active transaction")
					return
				}
				p = M{"transactionId": tid}
			case "Reset":
				p = M{"type": "Immediate"}
			case "ClearChargingProfile":
				p = M{"chargingProfileId": a.EVSE}
			case "GetCompositeSchedule":
				p = M{"evseId": a.EVSE, "duration": 3600, "chargingRateUnit": "W"}
			default:
				bad("Unknown command")
				return
			}
			out["id"], e = queue(ctx, tx, id, a.EVSE, act, p, nil)
			out["status"] = "Queued"
		}
	case "sites":
		if id == "" {
			if !allowed(u) {
				deny(w)
				return
			}
			if !validID.MatchString(a.Site) || a.Name == "" || a.City == "" || a.Tariff <= 0 || a.CapacityW < 1000 {
				bad("Enter site code, city, capacity and tariff")
				return
			}
			site = a.Site
			target = site
			_, e = tx.Exec(ctx, "INSERT INTO sites VALUES($1,$2,$3,$4,$5,$6)", site, u.Org, a.Name, a.City, a.CapacityW, a.Tariff)
			status = 201
			out["id"] = site
			break
		}
		if !allowed(u, "Operator", "Manager") || u.Site != "" && id != u.Site {
			deny(w)
			return
		}
		if a.CapacityW < 1000 || a.CapacityW > 100000000 {
			bad("Capacity must be between 1 and 100,000 kW")
			return
		}
		if a.PeakW < 0 || a.PeakW > a.CapacityW || !slices.Contains([]string{"", "fair", "priority", "deadline", "energy"}, a.Strategy) {
			bad("Invalid strategy or peak limit")
			return
		}
		if a.Strategy == "energy" && !a.PreviewOnly {
			bad("Energy target planning is preview-only")
			return
		}
		if len(a.Preferences) > 10000 {
			bad("Too many preferences")
			return
		}
		prefs := map[string]chargingPreference{}
		for _, p := range a.Preferences {
			k := fmt.Sprintf("%s/%d", p.Station, p.EVSE)
			if _, exists := prefs[k]; exists || p.Priority < 0 || p.Priority > 100 || p.EVSE < 1 {
				bad("Invalid or duplicate EVSE preference")
				return
			}
			prefs[k] = p
		}
		act = "SetChargingProfile"
		site = id
		siteSQL := "UPDATE sites SET capacity_w=$3 WHERE id=$1 AND org=$2 RETURNING id"
		siteArgs := []any{id,u.Org,a.CapacityW}
		if a.PreviewOnly { siteSQL = "SELECT id FROM sites WHERE id=$1 AND org=$2"; siteArgs = siteArgs[:2] }
		if tx.QueryRow(ctx, siteSQL, siteArgs...).Scan(&site) != nil {
			deny(w)
			return
		}
		if !a.PreviewOnly {
 var automatic bool
 if tx.QueryRow(ctx,`SELECT EXISTS(SELECT 1 FROM charging_policies WHERE site=$1 AND enabled AND auto_dispatch) OR EXISTS(SELECT 1 FROM commands c JOIN stations t ON t.id=c.station WHERE t.site=$1 AND c.auto_profile AND c.status IN (\'Queued\',\'Sent\'))`,site).Scan(&automatic)!=nil||automatic{fail(w,409,"Automatic profiles must be disabled and settled first");return}
 }
 rows, err := tx.Query(ctx, `SELECT v.station,v.evse,v.max_w FROM evses v JOIN stations t ON t.id=v.station WHERE t.site=$1 ORDER BY v.station,v.evse FOR UPDATE OF v`, id)
		if err != nil {
			dbErr(err)
			return
		}
		var ids []string
		var evs, dem []int
		for rows.Next() {
			var sid string
			var v, m int
			if err = rows.Scan(&sid, &v, &m); err != nil {
				rows.Close()
				dbErr(err)
				return
			}
			ids = append(ids, sid)
			evs = append(evs, v)
			dem = append(dem, m)
		}
		if err = rows.Err(); err != nil {
			dbErr(err)
			return
		}
		requests := make([]smartcharging.Request, len(dem))
		energyRequests := make([]smartcharging.EnergyRequest,len(dem))
		for i, d := range dem {
			key := fmt.Sprintf("%s/%d", ids[i], evs[i])
			p := prefs[key]
			requests[i] = smartcharging.Request{Demand: d, Priority: p.Priority, Deadline: p.Deadline}
			energyRequests[i] = smartcharging.EnergyRequest{Demand:d,RemainingWh:p.RemainingWh,Deadline:p.Deadline}
			delete(prefs, key)
		}
		if len(prefs) > 0 {
			bad("Preferences must refer to EVSEs in the selected site")
			return
		}
		if a.Strategy == "energy" {
			alloc, err := smartcharging.PlanEnergy(time.Now(),a.CapacityW,a.PeakW,energyRequests)
			if err != nil { bad(err.Error()); return }
			send(w,200,M{"status":"Preview","allocations":alloc,"stations":ids,"evses":evs})
			return
		}
		watts, err := smartcharging.Plan(a.CapacityW, a.PeakW, a.Strategy, requests)
		if err != nil {
			bad(err.Error())
			return
		}
		if a.PreviewOnly { send(w,200,M{"status":"Preview","watts":watts,"stations":ids,"evses":evs}); return }
		var cmds []string
		for i, v := range watts {
			cid, err := queue(ctx, tx, ids[i], evs[i], act, profile(evs[i], v), nil)
			if err != nil {
				dbErr(err)
				return
			}
			cmds = append(cmds, cid)
		}
		strategy := a.Strategy
		if strategy == "" {
			strategy = "fair"
		}
		out = M{"status": "Queued", "watts": watts, "commands": cmds, "strategy": strategy, "peakW": a.PeakW, "stations": ids, "evses": evs}
	case "incidents":
		if !allowed(u, "Operator", "Manager", "Technician") {
			deny(w)
			return
		}
		if !slices.Contains([]string{"Acknowledged", "Investigating", "Resolved"}, a.Status) {
			bad("Invalid state")
			return
		}
		act = "Incident " + a.Status
		e = tx.QueryRow(ctx, `UPDATE incidents i SET status=$2,updated=now() FROM stations t JOIN sites l ON l.id=t.site WHERE i.station=t.id AND i.id=$1 AND l.org=$3 AND ($4='' OR l.id=$4) RETURNING t.site`, id, a.Status, u.Org, u.Site).Scan(&site)
		if e != nil {
			deny(w)
			return
		}
		_, e = tx.Exec(ctx, "INSERT INTO incident_actions(incident,actor,status,note) VALUES($1,$2,$3,$4)", id, u.Email, a.Status, a.Note)
		out["status"] = a.Status
	case "members":
		if !allowed(u) {
			deny(w)
			return
		}
		if !strings.Contains(a.Email, "@") || len(a.Password) < 10 || a.Name == "" || !slices.Contains([]string{"Operator", "Manager", "Technician", "Finance", "Driver"}, a.Role) || a.Role == "Manager" && a.Site == "" {
			bad("Check email, password, role and site")
			return
		}
		if a.Site != "" && tx.QueryRow(ctx, "SELECT id FROM sites WHERE id=$1 AND org=$2", a.Site, u.Org).Scan(&site) != nil {
			deny(w)
			return
		}
		target = a.Email
		status = 201
		out["email"] = a.Email
		_, e = tx.Exec(ctx, "INSERT INTO users VALUES($1,$2,$3,$4,NULLIF($5,''),$6)", strings.ToLower(a.Email), a.Name, u.Org, a.Role, site, auth.Hash(a.Password))
	case "simulation":
		if !allowed(u, "Operator") || u.Org != "NUSA" {
			deny(w)
			return
		}
		act = "Simulate " + a.Action
		if a.Station == "" && (a.Percent < 1 || a.Percent > 100) {
			bad("Select a device or percentage")
			return
		}
		rows, err := tx.Query(ctx, "SELECT t.id FROM stations t JOIN sites l ON t.site=l.id WHERE l.org=$1 AND ($2='' OR t.site=$2) AND ($3='' OR t.id=$3) ORDER BY t.id", u.Org, u.Site, a.Station)
		if err != nil {
			dbErr(err)
			return
		}
		var ids []string
		for rows.Next() {
			var sid string
			if rows.Scan(&sid) == nil {
				ids = append(ids, sid)
			}
		}
		rows.Close()
		if len(ids) == 0 {
			deny(w)
			return
		}
		if a.Station == "" {
			ids = ids[:(len(ids)*a.Percent+99)/100]
		}
		target = strconv.Itoa(len(ids)) + " devices"
		if a.Station != "" {
			target = a.Station
		}
		b, _ := json.Marshal(M{"action": a.Action, "stations": ids})
		req, err := http.NewRequestWithContext(ctx, "POST", s.SimURL+"/inject", bytes.NewReader(b))
		if err != nil {
			bad("Invalid simulator URL")
			return
		}
		req.Header.Set("Authorization", "Bearer "+s.SimKey)
		res, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
		if err != nil {
			fail(w, 503, "Simulator is unavailable")
			return
		}
		defer res.Body.Close()
		if res.StatusCode != 200 || json.NewDecoder(res.Body).Decode(&out) != nil {
			bad("Simulator rejected the request")
			return
		}
	}
	if e == nil {
		e = audit(ctx, tx, u, site, act, target)
	}
	if e == nil {
		e = tx.Commit(ctx)
	}
	if e != nil {
		dbErr(e)
		return
	}
	if s.NotifyDispatch!=nil && (kind=="stations" || kind=="sites" || kind=="reservations"){s.NotifyDispatch(ctx)}
	send(w, status, out)
}
