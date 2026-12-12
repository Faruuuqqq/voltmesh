package csms

import (
 "bytes"
 "chargegrid/database"
 "chargegrid/internal/auth"
 "context"
 "encoding/json"
 "net/http/httptest"
 "os"
 "testing"
 "time"

 "github.com/jackc/pgx/v5/pgxpool"
)

func TestShadowPolicyIntegration(t *testing.T) {
 dsn:=os.Getenv("TEST_DATABASE_URL");if dsn==""{t.Skip("requires isolated PostgreSQL")}
 ctx:=context.Background()
 must:=func(err error){t.Helper();if err!=nil{t.Fatal(err)}}
 must(database.Migrate(dsn))
 db,err:=pgxpool.New(ctx,dsn);must(err);defer db.Close()
 org,id,station:=auth.ID(),auth.ID(),auth.ID()
 exec:=func(sql string,args ...any){t.Helper();_,e:=db.Exec(ctx,sql,args...);must(e)}
 exec("INSERT INTO organizations(id,name) VALUES($1,'Policy test')",org)
 defer func(){db.Exec(ctx,"DELETE FROM commands WHERE station=$1",station);db.Exec(ctx,"DELETE FROM audit WHERE org=$1",org);db.Exec(ctx,"DELETE FROM sessions WHERE station=$1",station);db.Exec(ctx,"DELETE FROM evses WHERE station=$1",station);db.Exec(ctx,"DELETE FROM stations WHERE id=$1",station);db.Exec(ctx,"DELETE FROM sites WHERE id=$1",id);db.Exec(ctx,"DELETE FROM organizations WHERE id=$1",org)}()
 exec("INSERT INTO sites(id,org,name,city,capacity_w,tariff) VALUES($1,$2,'Test','Test',10000,2500)",id,org)
 exec("INSERT INTO stations(id,site,serial,vendor,model,credential,online,lease_until) VALUES($1,$2,$1,'Test','Test',$3,true,now()+interval '90 seconds')",station,id,[]byte{1})
 exec("INSERT INTO evses(station,evse,max_w) VALUES($1,1,7000),($1,2,7000)",station)
 exec("INSERT INTO sessions(station,id,evse,status,started,tariff) VALUES($1,'one',1,'Charging',now(),2500),($1,'two',2,'Charging',now(),2500)",station)
 s:=New(db);s.Key=[]byte("policy-test-secret")
 call:=func(method,path string,who auth.User,p any,want int) []byte{
  t.Helper();token,e:=who.Sign(s.Key);must(e)
  raw,e:=json.Marshal(p);must(e)
  req:=httptest.NewRequest(method,"/api/v1/"+path,bytes.NewReader(raw))
  req.Header.Set("Authorization","Bearer "+token);req.Header.Set("Content-Type","application/json");req.Header.Set("Idempotency-Key","policy-test")
  rec:=httptest.NewRecorder();s.Router().ServeHTTP(rec,req)
  if rec.Code!=want{t.Fatalf("%s: %d want %d: %s",path,rec.Code,want,rec.Body.String())}
  return rec.Body.Bytes()
 }
 admin:=auth.User{Org:org,Role:"Admin",Email:"policy-test@example.test"}
 other:=auth.User{Org:"other",Role:"Admin",Email:"other@example.test"}
 path:="sites/"+id+"/charging-policy"
 p:=policyInput{Enabled:true,Strategy:"fair",PeakW:8000}
 call("POST",path,other,p,404)
 call("POST",path,admin,p,200)
 check:=func(want []int){
  t.Helper();must(s.recalculatePolicy(ctx,id))
  var body struct{Plan []shadowAllocation;PlannedAt time.Time}
  must(json.Unmarshal(call("GET",path,admin,nil,200),&body))
  if len(body.Plan)!=len(want)||body.PlannedAt.IsZero(){t.Fatalf("unexpected plan %+v",body)}
  for i,v:=range want{if body.Plan[i].Watts!=v{t.Fatalf("unexpected allocation %+v",body.Plan)}}
 }
 check([]int{4000,4000})
 exec("UPDATE sessions SET status='Ended',ended=now() WHERE station=$1 AND id='two'",station)
 check([]int{7000})
 call("POST","energy-targets",admin,targetInput{sessionRef:sessionRef{Station:station,ID:"one"},TargetWh:3000,Deadline:time.Now().Add(time.Hour)},200)
 p.Strategy="energy";call("POST",path,admin,p,200);must(s.recalculatePolicy(ctx,id))
 var energyPlan struct{Plan []shadowAllocation};must(json.Unmarshal(call("GET",path,admin,nil,200),&energyPlan))
 if len(energyPlan.Plan)!=1 || energyPlan.Plan[0].Watts<3000 || energyPlan.Plan[0].Watts>3100{t.Fatalf("energy plan: %+v",energyPlan)}
 var count int
 must(db.QueryRow(ctx,"SELECT count(*) FROM commands WHERE station=$1",station).Scan(&count))
 if count!=0{t.Fatal("shadow scheduler queued hardware commands")}
 var rows []map[string]any
 must(json.Unmarshal(call("GET","billing-discrepancies",admin,nil,200),&rows))
 if len(rows)!=1 || rows[0]["id"]!="two"{t.Fatalf("billing discrepancy missing: %+v",rows)}
 must(json.Unmarshal(call("GET","billing-discrepancies",other,nil,200),&rows))
 if len(rows)!=0{t.Fatal("cross-tenant discrepancy leak")}
 correction:=M{"station":station,"id":"two","reason":"Verified final meter"}
 call("POST","billing-corrections",other,correction,404)
 call("POST","billing-corrections",admin,correction,200)
 call("POST","billing-corrections",admin,correction,200)
 must(db.QueryRow(ctx,"SELECT count(*) FROM billing_adjustments WHERE station=$1",station).Scan(&count));if count!=1{t.Fatal("duplicate billing adjustment")}
 must(json.Unmarshal(call("GET","billing-discrepancies",admin,nil,200),&rows));if len(rows)!=0{t.Fatal("discrepancy not resolved")}
 p.Enabled=false
 call("POST",path,admin,p,200)
 must(s.recalculatePolicy(ctx,id))
 var disabled struct{Enabled bool; Plan []shadowAllocation}
 must(json.Unmarshal(call("GET",path,admin,nil,200),&disabled))
 if disabled.Enabled||len(disabled.Plan)!=0{t.Fatalf("disabled policy retained plan: %+v",disabled)}
 p.Enabled=true;p.AutoDispatch=true;p.Strategy="fair"
 call("POST",path,admin,p,403)
 s.AutoSimulation=true
 call("POST",path,admin,p,200);must(s.recalculatePolicy(ctx,id))
 must(db.QueryRow(ctx,"SELECT count(*) FROM commands WHERE station=$1 AND auto_profile AND status='Queued'",station).Scan(&count));if count!=1{t.Fatalf("expected idle reduction, got %d",count)}
 must(s.recalculatePolicy(ctx,id));must(db.QueryRow(ctx,"SELECT count(*) FROM commands WHERE station=$1 AND auto_profile",station).Scan(&count));if count!=1{t.Fatal("queued duplicate before acknowledgement")}
 exec("UPDATE commands SET status='Timeout' WHERE station=$1 AND auto_profile",station);must(s.recalculatePolicy(ctx,id))
 var state string;must(db.QueryRow(ctx,"SELECT dispatch_state FROM charging_policies WHERE site=$1",id).Scan(&state));if state!="BlockedByFailure"{t.Fatal(state)}
}
