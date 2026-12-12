package smartcharging

// ProfileDelta expresses an upper-bound transition. Applied is the last
// acknowledged limit for the current connection generation; when unknown,
// use the rated maximum as a conservative upper bound.
type ProfileDelta struct{ Current, Desired int }

// ReductionFirst returns only reductions if any are needed. Increases are
// permitted only when all previous reductions have been acknowledged and
// the complete desired plan fits the budget.
func ReductionFirst(budget int,ports []ProfileDelta)([]int,string){
 reductions,increases:=[]int{},[]int{}
 var total int64
 for i,p:=range ports{
  if p.Current<0||p.Desired<0{return nil,"Invalid"}
  total+=int64(p.Desired)
  if p.Desired<p.Current{reductions=append(reductions,i)}
  if p.Desired>p.Current{increases=append(increases,i)}
 }
 if budget<0||total>int64(budget){return nil,"OverBudget"}
 if len(reductions)>0{return reductions,"Reducing"}
 if len(increases)>0{return increases,"Increasing"}
 return nil,"Stable"
}
