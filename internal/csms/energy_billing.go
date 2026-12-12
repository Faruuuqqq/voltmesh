package csms
import(
 "chargegrid/internal/auth"
 "encoding/json"
 "errors"
 "net/http"
 "strings"
 "time"
 "github.com/jackc/pgx/v5"
)
type sessionRef struct{ Station string `json:"station"`; ID string `json:"id"` }
type targetInput struct{ sessionRef; TargetWh int64 `json:"targetWh"`; Deadline time.Time `json:"deadline"` }
func(s *Server) energyTarget(w http.ResponseWriter,r *http.Request,u auth.User){
 if !allowed(u,"Operator","Manager"){deny(w);return}
 var p targetInput
 if json.NewDecoder(r.Body).Decode(&p)!=nil||p.TargetWh<1||p.TargetWh>1000000000||!p.Deadline.After(time.Now())||p.Deadline.After(time.Now().Add(30*24*time.Hour)){fail(w,400,"Invalid target or deadline");return}
 ctx:=r.Context();tx,err:=s.DB.Begin(ctx);if err!=nil{fail(w,503,"Unavailable");return};defer tx.Rollback(ctx)
 var site string;var energy int64
 err=tx.QueryRow(ctx,`SELECT t.site,x.energy_wh FROM sessions x JOIN stations t ON t.id=x.station JOIN sites l ON l.id=t.site WHERE x.station=$1 AND x.id=$2 AND l.org=$3 AND ($4='' OR l.id=$4) AND x.ended IS NULL AND x.status IN ('Charging','Suspended') FOR UPDATE OF x`,p.Station,p.ID,u.Org,u.Site).Scan(&site,&energy)
 if err!=nil{fail(w,404,"Active session not found");return}
 if p.TargetWh<energy{fail(w,400,"Target is below delivered energy");return}
 _,err=tx.Exec(ctx,`INSERT INTO energy_targets(station,id,target_wh,deadline) VALUES($1,$2,$3,$4) ON CONFLICT(station,id) DO UPDATE SET target_wh=excluded.target_wh,deadline=excluded.deadline,updated=now()`,p.Station,p.ID,p.TargetWh,p.Deadline)
 if err==nil{err=audit(ctx,tx,u,site,"Set energy target",p.ID)}
 if err==nil{err=tx.Commit(ctx)};if err!=nil{fail(w,503,"Could not save target");return}
 send(w,200,M{"status":"Saved","remainingWh":p.TargetWh-energy})
}
func(s *Server) billingCorrection(w http.ResponseWriter,r *http.Request,u auth.User){
 if !allowed(u,"Finance"){deny(w);return}
 var p struct{sessionRef;Reason string `json:"reason"`}
 key:=r.Header.Get("Idempotency-Key")
 if json.NewDecoder(r.Body).Decode(&p)!=nil||len(strings.TrimSpace(p.Reason))<8||len(p.Reason)>1000||key==""||len(key)>120{fail(w,400,"Reason and idempotency key required");return}
 ctx:=r.Context();tx,err:=s.DB.Begin(ctx);if err!=nil{fail(w,503,"Unavailable");return};defer tx.Rollback(ctx)
 var site,status string;var expected int64
 err=tx.QueryRow(ctx,`SELECT t.site,x.status,(x.energy_wh*x.tariff::bigint+500)/1000 FROM sessions x JOIN stations t ON t.id=x.station JOIN sites l ON l.id=t.site WHERE x.station=$1 AND x.id=$2 AND l.org=$3 AND ($4='' OR l.id=$4) FOR UPDATE OF x`,p.Station,p.ID,u.Org,u.Site).Scan(&site,&status,&expected)
 if err!=nil{fail(w,404,"Session not found");return}
 if status!="Ended"{fail(w,409,"Only finalized sessions can be corrected");return}
 var prior int64;var reason string
 err=tx.QueryRow(ctx,"SELECT delta,reason FROM billing_adjustments WHERE station=$1 AND id=$2 AND request_id=$3",p.Station,p.ID,key).Scan(&prior,&reason)
 if err==nil{if reason!=p.Reason{fail(w,409,"Idempotency key reused");return};send(w,200,M{"status":"Already recorded","delta":prior});return}
 if !errors.Is(err,pgx.ErrNoRows){fail(w,503,"Unavailable");return}
 var effective int64
 err=tx.QueryRow(ctx,`SELECT coalesce((SELECT cost FROM billing WHERE station=$1 AND id=$2),0)+coalesce((SELECT sum(delta)::bigint FROM billing_adjustments WHERE station=$1 AND id=$2),0)`,p.Station,p.ID).Scan(&effective)
 if err!=nil{fail(w,503,"Unavailable");return}
 delta:=expected-effective
 _,err=tx.Exec(ctx,"INSERT INTO billing_adjustments(station,id,delta,reason,actor,request_id) VALUES($1,$2,$3,$4,$5,$6)",p.Station,p.ID,delta,p.Reason,u.Email,key)
 if err==nil{err=audit(ctx,tx,u,site,"Billing correction",p.ID)}
 if err==nil{err=tx.Commit(ctx)};if err!=nil{fail(w,503,"Could not record correction");return}
 send(w,200,M{"status":"Recorded","delta":delta,"effectiveCost":expected})
}
