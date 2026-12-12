package dispatchrpc

import (
 "context"
 "net"
 "sync/atomic"
 "testing"
 "time"

 "google.golang.org/grpc"
 "go.opentelemetry.io/otel"
 "go.opentelemetry.io/otel/propagation"
 sdktrace "go.opentelemetry.io/otel/sdk/trace"
 "go.opentelemetry.io/otel/sdk/trace/tracetest"
 "go.opentelemetry.io/otel/trace"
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

func TestTracePropagation(t *testing.T){
 recorder:=tracetest.NewSpanRecorder()
 provider:=sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
 previousProvider,previousPropagator:=otel.GetTracerProvider(),otel.GetTextMapPropagator()
 otel.SetTracerProvider(provider);otel.SetTextMapPropagator(propagation.TraceContext{})
 defer func(){otel.SetTracerProvider(previousProvider);otel.SetTextMapPropagator(previousPropagator);_ = provider.Shutdown(context.Background())}()
 l,err:=net.Listen("tcp","127.0.0.1:0");if err!=nil{t.Fatal(err)}
 g:=NewServer("test-only-secret",func(context.Context){})
 go g.Serve(l);defer g.Stop()
 ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel()
 parent,span:=provider.Tracer("test").Start(ctx,"api.write")
 traceID:=span.SpanContext().TraceID()
 var success atomic.Int32
 n,err:=NewNotifier(ctx,l.Addr().String(),"test-only-secret",func(){},func(){success.Add(1)})
 if err!=nil{t.Fatal(err)};defer n.Close()
 n.Notify(parent);span.End()
 deadline:=time.Now().Add(3*time.Second)
 for success.Load()==0 && time.Now().Before(deadline){time.Sleep(10*time.Millisecond)}
 if success.Load()!=1{t.Fatal("RPC did not succeed")}
 var client,server bool
 for _,s:=range recorder.Ended(){
  if s.SpanContext().TraceID()!=traceID{continue}
  if s.SpanKind()==trace.SpanKindClient{client=true}
  if s.SpanKind()==trace.SpanKindServer{server=true}
 }
 if !client || !server{t.Fatalf("trace missing linked client/server spans: %t %t",client,server)}
}
