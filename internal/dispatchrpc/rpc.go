// Package dispatchrpc implements the small internal protobuf wake-up contract.
// It uses standard protobuf Empty messages and a handwritten service descriptor.
package dispatchrpc

import (
 "context"
 "crypto/subtle"
 "net"
 "strings"
 "sync"
 "time"

 "go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
 "google.golang.org/grpc"
 "google.golang.org/grpc/codes"
 "google.golang.org/grpc/credentials/insecure"
 "google.golang.org/grpc/credentials"
 "google.golang.org/grpc/metadata"
 "google.golang.org/grpc/status"
 "google.golang.org/protobuf/types/known/emptypb"
)

const method="/voltmesh.dispatch.v1.Dispatch/Wake"

type wakeServer interface { Wake(context.Context,*emptypb.Empty)(*emptypb.Empty,error) }
type service struct{ secret string; notify func(context.Context) }
func (s *service) Wake(ctx context.Context,_ *emptypb.Empty)(*emptypb.Empty,error) {
 md,_:=metadata.FromIncomingContext(ctx)
 keys:=md.Get("authorization")
 if len(keys)!=1 || subtle.ConstantTimeCompare([]byte(keys[0]),[]byte("Bearer "+s.secret))!=1 {
  return nil,status.Error(codes.Unauthenticated,"invalid service credentials")
 }
 s.notify(ctx)
 return &emptypb.Empty{},nil
}
func handler(srv any,ctx context.Context,dec func(any)error,interceptor grpc.UnaryServerInterceptor)(any,error) {
 req:=new(emptypb.Empty)
 if err:=dec(req);err!=nil{return nil,err}
 if interceptor==nil{return srv.(wakeServer).Wake(ctx,req)}
 return interceptor(ctx,req,&grpc.UnaryServerInfo{Server:srv,FullMethod:method},func(ctx context.Context,r any)(any,error){return srv.(wakeServer).Wake(ctx,r.(*emptypb.Empty))})
}
func NewServer(secret string,notify func(context.Context),opts ...grpc.ServerOption)*grpc.Server {
 opts=append(opts,grpc.StatsHandler(otelgrpc.NewServerHandler()),grpc.MaxRecvMsgSize(1024))
 g:=grpc.NewServer(opts...)
 g.RegisterService(&grpc.ServiceDesc{ServiceName:"voltmesh.dispatch.v1.Dispatch",HandlerType:(*wakeServer)(nil),Methods:[]grpc.MethodDesc{{MethodName:"Wake",Handler:handler}},Metadata:"proto/voltmesh/dispatch/v1/dispatch.proto"},&service{secret:secret,notify:notify})
 return g
}
func Serve(ctx context.Context,addr,secret string,notify func(context.Context),opts ...grpc.ServerOption)error {
 l,err:=net.Listen("tcp",addr);if err!=nil{return err}
 g:=NewServer(secret,notify,opts...)
 go func(){<-ctx.Done();g.Stop()}()
 go func(){_ = g.Serve(l)}()
 return nil
}

type target struct{ conn *grpc.ClientConn; pending chan context.Context }
type Notifier struct{ targets []target; cancel context.CancelFunc; wg sync.WaitGroup }

func NewNotifier(ctx context.Context,addresses,secret string,onFailure func(),onSuccess func(),transport ...credentials.TransportCredentials)(*Notifier,error){
 ctx,cancel:=context.WithCancel(ctx)
 n:=&Notifier{cancel:cancel}
 for _,addr:=range strings.Split(addresses,","){
  addr=strings.TrimSpace(addr);if addr==""{continue}
  creds:=insecure.NewCredentials();if len(transport)>0{creds=transport[0]}
 c,err:=grpc.NewClient(addr,grpc.WithTransportCredentials(creds),grpc.WithStatsHandler(otelgrpc.NewClientHandler()))
  if err!=nil{n.Close();return nil,err}
  t:=target{conn:c,pending:make(chan context.Context,1)}
  n.targets=append(n.targets,t)
  n.wg.Add(1)
  go func(t target){
   defer n.wg.Done()
   for{
    select{
    case <-ctx.Done():return
    case parent:=<-t.pending:
     call,cancel:=context.WithTimeout(context.WithoutCancel(parent),500*time.Millisecond)
     call=metadata.NewOutgoingContext(call,metadata.Pairs("authorization","Bearer "+secret))
     err:=t.conn.Invoke(call,method,&emptypb.Empty{},&emptypb.Empty{})
     cancel()
     if err!=nil{onFailure()}else if onSuccess!=nil{onSuccess()}
    }
   }
  }(t)
 }
 return n,nil
}
// Notify never waits for the network. Coalesced/missed wakes are recovered by polling.
func(n *Notifier)Notify(ctx context.Context){
 for _,t:=range n.targets{select{case t.pending<-context.WithoutCancel(ctx):default:}}
}
func(n *Notifier)Close(){
 n.cancel()
 for _,t:=range n.targets{_ = t.conn.Close()}
 n.wg.Wait()
}
