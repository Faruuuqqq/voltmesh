package coordination

import (
 "context"
 "os"
 "sync"
 "sync/atomic"
 "testing"
 "time"
 "fmt"
)

func TestSharedRateLimit(t *testing.T) {
 url:=os.Getenv("TEST_REDIS_URL")
 if url=="" {t.Skip("requires isolated Redis")}
 a,e:=New(url);if e!=nil {t.Fatal(e)};defer a.Close()
 b,e:=New(url);if e!=nil {t.Fatal(e)};defer b.Close()
 key:=fmt.Sprintf("test-%d",time.Now().UnixNano())
 var wg sync.WaitGroup
 var accepted,failed atomic.Int32
 for i:=0;i<20;i++ {
  wg.Add(1)
  go func(i int){defer wg.Done();l:=a;if i%2==1 {l=b}
   ok,err:=l.Allow(context.Background(),key,5,time.Minute)
   if err!=nil {failed.Add(1)} else if ok {accepted.Add(1)}
  }(i)
 }
 wg.Wait()
 if accepted.Load()!=5 || failed.Load()!=0 {t.Fatalf("accepted=%d failed=%d",accepted.Load(),failed.Load())}
}
