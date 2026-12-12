package smartcharging

import ("testing";"time")

func TestEnergyPlan(t *testing.T) {
 now:=time.Unix(0,0)
 wh:=int64(4000)
 zero:=int64(0)
 req:=[]EnergyRequest{{Demand:7000,RemainingWh:&wh,Deadline:now.Add(time.Hour)},{Demand:7000},{Demand:7000,RemainingWh:&zero,Deadline:now.Add(time.Hour)}}
 a,e:=PlanEnergy(now,10000,0,req)
 if e!=nil || a[0].Watts!=4000 || a[1].Watts!=6000 || a[2].Watts!=0 || !a[0].OnTrack {t.Fatalf("%+v %v",a,e)}
 a,e=PlanEnergy(now,10000,2000,req)
 if e!=nil || a[0].Watts!=2000 || a[0].OnTrack || a[1].Watts!=0 {t.Fatalf("%+v %v",a,e)}
 req[0].Deadline=now
 a,e=PlanEnergy(now,10000,0,req)
 if e!=nil || a[0].OnTrack || a[0].Watts!=7000 {t.Fatalf("%+v %v",a,e)}
}
