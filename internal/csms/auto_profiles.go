package csms
import(
 "chargegrid/internal/smartcharging"
 "context"
 "fmt"
 "time"
 "github.com/jackc/pgx/v5"
)
// Called with the site and policy row locked. This is simulator-only, not
// certified electrical protection. No increases while any port is offline.
func(s *Server) applySimulationPlan(ctx context.Context,tx pgx.Tx,site string,cap,peak int,plan []shadowAllocation,updated time.Time)error{
 state:=func(v string)error{_,e:=tx.Exec(ctx,"UPDATE charging_policies SET dispatch_state=$2 WHERE site=$1",site,v);return e}
 var pending,failed bool
 err:=tx.QueryRow(ctx,`SELECT coalesce(bool_or(c.status IN ('Queued','Sent')),false),
 coalesce(bool_or(c.auto_profile AND c.created>=$2 AND c.status IN ('Rejected','Timeout')),false)
 FROM commands c JOIN stations t ON t.id=c.station WHERE t.site=$1 AND c.action IN ('SetChargingProfile','ClearChargingProfile')`,site,updated).Scan(&pending,&failed)
 if err!=nil{return err};if pending{return state("AwaitingAcknowledgement")};if failed{return state("BlockedByFailure")}
 desired:=map[string]int{};for _,p:=range plan{desired[fmt.Sprintf("%s/%d",p.Station,p.EVSE)]=p.Watts}
 rows,err:=tx.Query(ctx,`SELECT e.station,e.evse,e.max_w,e.applied_w,e.applied_generation,t.generation,t.online AND t.lease_until>now()
 FROM evses e JOIN stations t ON t.id=e.station WHERE t.site=$1 ORDER BY e.station,e.evse FOR UPDATE OF e`,site)
 if err!=nil{return err}
 type port struct{station string;ev int}
 var ports []port;var changes []smartcharging.ProfileDelta;offline:=false
 for rows.Next(){
  var p port;var rated int;var applied *int;var ack *int64;var gen int64;var online *bool
  if err=rows.Scan(&p.station,&p.ev,&rated,&applied,&ack,&gen,&online);err!=nil{rows.Close();return err}
  if online==nil||!*online{offline=true}
  current:=rated
  if applied!=nil&&ack!=nil&&*ack==gen{current=*applied}
  want:=desired[fmt.Sprintf("%s/%d",p.station,p.ev)]
  ports=append(ports,p);changes=append(changes,smartcharging.ProfileDelta{Current:current,Desired:want})
 }
 rows.Close();if err=rows.Err();err!=nil{return err}
 if offline{return state("BlockedOffline")}
 if peak>0{cap=min(cap,peak)}
 indices,stage:=smartcharging.ReductionFirst(cap,changes)
 for _,i:=range indices{
  p:=ports[i]
  id,e:=queue(ctx,tx,p.station,p.ev,"SetChargingProfile",profile(p.ev,changes[i].Desired),nil);if e!=nil{return e}
  if _,e=tx.Exec(ctx,"UPDATE commands SET auto_profile=true WHERE id=$1",id);e!=nil{return e}
 }
 return state(stage)
}
