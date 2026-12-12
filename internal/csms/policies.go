package csms

import (
 "chargegrid/internal/auth"
 "chargegrid/internal/smartcharging"
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "log"
 "net/http"
 "slices"
 "time"

 "github.com/go-chi/chi/v5"
 "github.com/jackc/pgx/v5"
)

type policyInput struct {
 Enabled bool `json:"enabled"`
 AutoDispatch bool `json:"autoDispatch"`
 Strategy string `json:"strategy"`
 PeakW int `json:"peakW"`
 Preferences []chargingPreference `json:"preferences"`
}
type shadowAllocation struct {
 Station string `json:"station"`
 EVSE int `json:"evse"`
 Watts int `json:"watts"`
 RequiredWatts int64 `json:"requiredWatts,omitempty"`
 OnTrack *bool `json:"onTrack,omitempty"`
}
func (s *Server) chargingPolicy(w http.ResponseWriter,r *http.Request,u auth.User) {
 id:=chi.URLParam(r,"id")
 if !allowed(u,"Operator","Manager") || (u.Site!="" && u.Site!=id) {deny(w);return}
 ctx,cancel:=context.WithTimeout(r.Context(),10*time.Second)
 defer cancel()
 if r.Method==http.MethodGet {
  var body json.RawMessage
  err:=s.DB.QueryRow(ctx,`SELECT json_build_object('site',l.id,'enabled',coalesce(p.enabled,false),
   'autoDispatch',coalesce(p.auto_dispatch,false),'dispatchState',coalesce(p.dispatch_state,'Shadow'),'simulationEnabled',$3::boolean,'strategy',coalesce(p.strategy,'fair'),'peakW',coalesce(p.peak_w,0),'preferences',coalesce(p.preferences,'[]'::jsonb),
   'plan',p.shadow_plan,'plannedAt',p.planned_at) FROM sites l LEFT JOIN charging_policies p ON p.site=l.id
   WHERE l.id=$1 AND l.org=$2`,id,u.Org,s.AutoSimulation).Scan(&body)
  if errors.Is(err,pgx.ErrNoRows) {fail(w,404,"Site not found");return}
  if err!=nil {fail(w,503,"Policy unavailable");return}
  send(w,200,body);return
 }
 var p policyInput
 if json.NewDecoder(r.Body).Decode(&p)!=nil || !slices.Contains([]string{"fair","priority","deadline","energy"},p.Strategy) || p.PeakW<0 || len(p.Preferences)>10000 {fail(w,400,"Invalid charging policy");return}
 if p.AutoDispatch && (!s.AutoSimulation || !allowed(u)){deny(w);return}
 tx,err:=s.DB.Begin(ctx);if err!=nil {fail(w,503,"Database unavailable");return}
 defer tx.Rollback(ctx)
 var capacity int
 err=tx.QueryRow(ctx,"SELECT capacity_w FROM sites WHERE id=$1 AND org=$2 FOR UPDATE",id,u.Org).Scan(&capacity)
 if errors.Is(err,pgx.ErrNoRows) {fail(w,404,"Site not found");return}
 if err!=nil {fail(w,503,"Policy unavailable");return}
 var pending bool
 if err=tx.QueryRow(ctx,`SELECT EXISTS(SELECT 1 FROM commands c JOIN stations t ON t.id=c.station WHERE t.site=$1 AND c.auto_profile AND c.status IN ('Queued','Sent'))`,id).Scan(&pending);err!=nil{fail(w,503,"Policy unavailable");return}
 if pending{fail(w,409,"Wait for outstanding automatic profiles to settle");return}
 if p.PeakW>capacity {fail(w,400,"Peak exceeds configured site capacity");return}
 seen:=map[string]bool{}
 for _,v:=range p.Preferences {
  key:=fmt.Sprintf("%s/%d",v.Station,v.EVSE)
  if seen[key] || v.EVSE<1 || v.Priority<0 || v.Priority>100 || v.RemainingWh!=nil {fail(w,400,"Invalid or duplicate preference");return}
  seen[key]=true
  var exists bool
  if err=tx.QueryRow(ctx,`SELECT EXISTS(SELECT 1 FROM evses e JOIN stations t ON t.id=e.station WHERE t.site=$1 AND e.station=$2 AND e.evse=$3)`,id,v.Station,v.EVSE).Scan(&exists);err!=nil {fail(w,503,"Policy unavailable");return}
  if !exists {fail(w,400,"Preference outside selected site");return}
 }
 if p.Preferences==nil {p.Preferences=[]chargingPreference{}}
 raw,err:=json.Marshal(p.Preferences)
 if err==nil {
  _,err=tx.Exec(ctx,`INSERT INTO charging_policies(site,enabled,strategy,peak_w,preferences,auto_dispatch)
   VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(site) DO UPDATE SET enabled=excluded.enabled,strategy=excluded.strategy,
   peak_w=excluded.peak_w,preferences=excluded.preferences,updated=now(),shadow_plan=NULL,planned_at=NULL,auto_dispatch=excluded.auto_dispatch,dispatch_state='Shadow'`,id,p.Enabled,p.Strategy,p.PeakW,raw,p.AutoDispatch)
 }
 if err==nil {err=audit(ctx,tx,u,id,"Charging policy (shadow)",id)}
 if err==nil {err=tx.Commit(ctx)}
 if err!=nil {log.Println("save policy",err);fail(w,503,"Could not save policy");return}
 send(w,200,M{"status":"Saved","mode":map[bool]string{true:"simulation",false:"shadow"}[p.AutoDispatch],"enabled":p.Enabled})
}

// Recalculate only proposed limits. Neither this worker nor the policy API queues
// a physical OCPP command. Offline, idle and incomplete EVSEs receive no allocation.
func (s *Server) runPolicies(ctx context.Context) {
 ticker:=time.NewTicker(10*time.Second)
 defer ticker.Stop()
 for {
  if err:=s.recalculatePolicies(ctx);err!=nil && ctx.Err()==nil {log.Println("shadow charging",err)}
  select {case <-ctx.Done():return;case <-ticker.C:}
 }
}
func (s *Server) recalculatePolicies(ctx context.Context) error {
 rows,err:=s.DB.Query(ctx,"SELECT site FROM charging_policies WHERE enabled ORDER BY site")
 if err!=nil {return err}
 var sites []string
 for rows.Next(){var id string;if err=rows.Scan(&id);err!=nil {rows.Close();return err};sites=append(sites,id)}
 rows.Close();if err=rows.Err();err!=nil{return err}
 for _,id:=range sites {if err=s.recalculatePolicy(ctx,id);err!=nil{return err}}
 return nil
}
func (s *Server) recalculatePolicy(ctx context.Context,id string) error {
 tx,err:=s.DB.Begin(ctx);if err!=nil{return err}
 defer tx.Rollback(ctx)
 var cap,peak int
 var strategy string
 var raw []byte
 var auto bool
 var updated time.Time
 if err=tx.QueryRow(ctx,"SELECT capacity_w FROM sites WHERE id=$1 FOR UPDATE SKIP LOCKED",id).Scan(&cap);errors.Is(err,pgx.ErrNoRows){return nil}else if err!=nil{return err}
 // Lock the policy so concurrent scheduler replicas and edits cannot publish stale plans.
 err=tx.QueryRow(ctx,`SELECT l.capacity_w,p.peak_w,p.strategy,p.preferences,p.auto_dispatch,p.updated FROM charging_policies p
 JOIN sites l ON l.id=p.site WHERE p.site=$1 AND p.enabled FOR UPDATE OF p SKIP LOCKED`,id).Scan(&cap,&peak,&strategy,&raw,&auto,&updated)
 if errors.Is(err,pgx.ErrNoRows){return nil};if err!=nil{return err}
 var prefs []chargingPreference
 if err=json.Unmarshal(raw,&prefs);err!=nil{return err}
 hints:=map[string]chargingPreference{}
 for _,p:=range prefs{hints[fmt.Sprintf("%s/%d",p.Station,p.EVSE)]=p}
 rows,err:=tx.Query(ctx,`SELECT e.station,e.evse,e.max_w,CASE WHEN g.target_wh IS NOT NULL THEN greatest(g.target_wh-x.energy_wh,0) END,g.deadline FROM evses e JOIN stations t ON t.id=e.station
 JOIN LATERAL(SELECT id,energy_wh FROM sessions x WHERE x.station=e.station AND x.evse=e.evse AND x.ended IS NULL AND x.status IN ('Charging','Started','Suspended') ORDER BY started DESC NULLS LAST,id LIMIT 1)x ON true
 LEFT JOIN energy_targets g ON g.station=e.station AND g.id=x.id
 WHERE t.site=$1 AND t.online AND t.lease_until>now()
 ORDER BY e.station,e.evse`,id)
 if err!=nil{return err}
 plan:=[]shadowAllocation{}
 req:=[]smartcharging.Request{}
 energyReq:=[]smartcharging.EnergyRequest{}
 for rows.Next(){
  var a shadowAllocation;var demand int;var remaining *int64;var deadline *time.Time
  if err=rows.Scan(&a.Station,&a.EVSE,&demand,&remaining,&deadline);err!=nil{rows.Close();return err}
  p:=hints[fmt.Sprintf("%s/%d",a.Station,a.EVSE)]
  plan=append(plan,a);req=append(req,smartcharging.Request{Demand:demand,Priority:p.Priority,Deadline:p.Deadline})
 er:=smartcharging.EnergyRequest{Demand:demand,RemainingWh:remaining};if deadline!=nil{er.Deadline=*deadline};energyReq=append(energyReq,er)
 }
 rows.Close();if err=rows.Err();err!=nil{return err}
 if strategy=="energy"{
 alloc,e:=smartcharging.PlanEnergy(time.Now(),cap,peak,energyReq);if e!=nil{return e}
 for i,a:=range alloc{plan[i].Watts=a.Watts;plan[i].RequiredWatts=a.RequiredWatts;on:=a.OnTrack;plan[i].OnTrack=&on}
 }else{
 watts,e:=smartcharging.Plan(cap,peak,strategy,req);if e!=nil{return e}
 for i,w:=range watts{plan[i].Watts=w}
 }
 data,err:=json.Marshal(plan);if err!=nil{return err}
 _,err=tx.Exec(ctx,"UPDATE charging_policies SET shadow_plan=$2,planned_at=now() WHERE site=$1",id,data)
 if err!=nil{return err}
 if auto && s.AutoSimulation{
  if err=s.applySimulationPlan(ctx,tx,id,cap,peak,plan,updated);err!=nil{return err}
 }
 return tx.Commit(ctx)
}
