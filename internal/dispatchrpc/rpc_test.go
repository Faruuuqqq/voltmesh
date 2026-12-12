package dispatchrpc

import (
 "context"
 "net"
 "sync/atomic"
 "testing"
 "time"

 "google.golang.org/grpc"
 "google.golang.org/grpc/codes"
 "google.golang.org/grpc/credentials/insecure"
 "google.golang.org/grpc/metadata"
 "google.golang.org/grpc/status"
 "google.golang.org/protobuf/types/known/emptypb"
)

func TestAuthenticatedWake(t *testing.T){
 l,err:=net.Listen("tcp","127.0.0.1:0");if err!=nil{t.Fatal(err)}
 var count atomic.Int32
 g:=NewServer("test-only-secret",func(context.Context){count.Add(1)})
 go g.Serve(l);defer g.Stop()
 c,err:=grpc.NewClient(l.Addr().String(),grpc.WithTransportCredentials(insecure.NewCredentials()));if err!=nil{t.Fatal(err)};defer c.Close()
 ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel()
 call:=func(ctx context.Context)error{return c.Invoke(ctx,method,&emptypb.Empty{},&emptypb.Empty{})}
 if err=call(ctx);status.Code(err)!=codes.Unauthenticated{t.Fatal(err)}
 if err=call(metadata.NewOutgoingContext(ctx,metadata.Pairs("authorization","Bearer test-only-secret")));err!=nil{t.Fatal(err)}
 if count.Load()!=1{t.Fatal(count.Load())}
 n,err:=NewNotifier(ctx,l.Addr().String(),"test-only-secret",func(){},nil);if err!=nil{t.Fatal(err)};defer n.Close()
 n.Notify(ctx)
 deadline:=time.Now().Add(2*time.Second)
 for count.Load()<2 && time.Now().Before(deadline){time.Sleep(10*time.Millisecond)}
 if count.Load()!=2{t.Fatal("notification missing")}
}
