package smartcharging

import (
 "errors"
 "math"
 "time"
)

type EnergyRequest struct {
 Demand int
 RemainingWh *int64 // nil: no target; zero: target reached
 Deadline time.Time
}
type EnergyAllocation struct {
 Watts int `json:"watts"`
 RequiredWatts int64 `json:"requiredWatts"`
 OnTrack bool `json:"onTrack"`
}

// PlanEnergy estimates the minimum average power required by each target.
// If the sum of minimums exceeds capacity, max-min fairness shares the
// shortage. Surplus is available to EVSEs without targets.
func PlanEnergy(now time.Time, capacity, peak int, req []EnergyRequest) ([]EnergyAllocation,error) {
 if capacity<0 || peak<0 {return nil,errors.New("negative capacity")}
 if peak>0 {capacity=min(capacity,peak)}
 targets:=make([]int,len(req))
 free:=make([]int,len(req))
 result:=make([]EnergyAllocation,len(req))
 for i,r:=range req {
  if r.Demand<0 {return nil,errors.New("negative demand")}
  if r.RemainingWh==nil {free[i]=r.Demand;continue}
  if *r.RemainingWh<0 || *r.RemainingWh>1000000000 || r.Deadline.IsZero() {return nil,errors.New("invalid energy target or deadline")}
  if *r.RemainingWh==0 {result[i].OnTrack=true;continue}
  seconds:=r.Deadline.Sub(now).Seconds()
  required:=int64(3600000000001)
  if seconds>=1 {required=int64(math.Ceil(float64(*r.RemainingWh)*3600/seconds))}
  result[i].RequiredWatts=required
  targets[i]=int(min(int64(r.Demand),required))
 }
 first:=Allocate(capacity,targets)
 for _,w:=range first {capacity-=w}
 second:=Allocate(capacity,free)
 for i:=range result {
  result[i].Watts=first[i]+second[i]
  result[i].OnTrack=req[i].RemainingWh==nil || result[i].RequiredWatts<=int64(result[i].Watts)
 }
 return result,nil
}
