package observability

import (
 "context"
 "time"

 "go.opentelemetry.io/otel"
 "go.opentelemetry.io/otel/attribute"
 "go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
 "go.opentelemetry.io/otel/propagation"
 "go.opentelemetry.io/otel/sdk/resource"
 sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// Configure installs an optional OTLP/gRPC exporter. No payloads or credentials are attached.
func Configure(ctx context.Context,endpoint,role,instance string)(func(),error){
 otel.SetTextMapPropagator(propagation.TraceContext{})
 if endpoint==""{return func(){},nil}
 exporter,err:=otlptracegrpc.New(ctx,otlptracegrpc.WithEndpoint(endpoint),otlptracegrpc.WithInsecure(),otlptracegrpc.WithTimeout(3*time.Second))
 if err!=nil{return nil,err}
 provider:=sdktrace.NewTracerProvider(
  sdktrace.WithResource(resource.NewSchemaless(attribute.String("service.name","voltmesh-"+role),attribute.String("service.instance.id",instance))),
  sdktrace.WithSampler(sdktrace.ParentBased(sdktrace.TraceIDRatioBased(1))),
  sdktrace.WithBatcher(exporter,sdktrace.WithExportTimeout(3*time.Second)))
 otel.SetTracerProvider(provider)
 return func(){shutdown,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel();_ = provider.Shutdown(shutdown)},nil
}
