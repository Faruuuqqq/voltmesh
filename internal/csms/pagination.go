package csms

import (
 "errors"
 "net/http"
 "strconv"
)

// Optional keyset paging preserves the legacy array response for existing clients.
// The last ID in a nonempty page is the next cursor.
func stationPage(r *http.Request)(int,string,error){
 q:=r.URL.Query()
 raw,after:=q.Get("limit"),q.Get("after")
 if raw==""{
  if after!=""{return 0,"",errors.New("after requires limit")}
  return 0,"",nil
 }
 limit,err:=strconv.Atoi(raw)
 if err!=nil||limit<1||limit>500||len(after)>128{return 0,"",errors.New("limit must be 1–500 and after at most 128 bytes")}
 return limit,after,nil
}
