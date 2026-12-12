package smartcharging
import("testing";"reflect")
func TestReductionFirst(t *testing.T){
 p:=[]ProfileDelta{{6000,2000},{2000,6000}}
 ids,state:=ReductionFirst(8000,p)
 if state!="Reducing"||!reflect.DeepEqual(ids,[]int{0}){t.Fatal(ids,state)}
 p[0].Current=2000
 ids,state=ReductionFirst(8000,p)
 if state!="Increasing"||!reflect.DeepEqual(ids,[]int{1}){t.Fatal(ids,state)}
 if _,state=ReductionFirst(7000,p);state!="OverBudget"{t.Fatal(state)}
}
