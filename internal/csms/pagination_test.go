package csms
import("net/http/httptest";"testing")
func TestStationPage(t *testing.T){
 for _,tc:=range []struct{query string;limit int;cursor string;ok bool}{
 {"",0,"",true},{"?limit=100&after=CS-001",100,"CS-001",true},{"?limit=1",1,"",true},{"?limit=501",0,"",false},{"?limit=-1",0,"",false},{"?after=x",0,"",false},{"?limit=abc",0,"",false},
 }{
  n,c,e:=stationPage(httptest.NewRequest("GET","/api/v1/stations"+tc.query,nil))
  if (e==nil)!=tc.ok || (tc.ok&&(n!=tc.limit||c!=tc.cursor)){t.Fatal(tc,n,c,e)}
 }
}
