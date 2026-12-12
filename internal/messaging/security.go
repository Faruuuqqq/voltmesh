package messaging

import (
 "crypto/tls"
 "crypto/x509"
 "errors"
 "os"
 "github.com/twmb/franz-go/pkg/kgo"
 "github.com/twmb/franz-go/pkg/sasl/scram"
)

// Explicit TLS and SASL options shared by producers and consumers. No insecure
// verification bypass is provided; SASL credentials are never sent in plaintext.
func securityOptions(get func(string)string)([]kgo.Opt,error){
 mode:=get("KAFKA_SECURITY_PROTOCOL")
 if mode==""{mode="PLAINTEXT"}
 user,password:=get("KAFKA_SASL_USERNAME"),get("KAFKA_SASL_PASSWORD")
 ca,cert,key:=get("KAFKA_CA_FILE"),get("KAFKA_CERT_FILE"),get("KAFKA_KEY_FILE")
 if mode=="PLAINTEXT"{
  if user!=""||password!=""||ca!=""||cert!=""||key!=""{return nil,errors.New("Kafka TLS/SASL options require SSL or SASL_SSL")}
  return nil,nil
 }
 if mode!="SSL"&&mode!="SASL_SSL"{return nil,errors.New("unsupported Kafka security protocol")}
 cfg:=&tls.Config{MinVersion:tls.VersionTLS12}
 if ca!=""{
  pem,err:=os.ReadFile(ca);if err!=nil{return nil,err}
  roots:=x509.NewCertPool();if !roots.AppendCertsFromPEM(pem){return nil,errors.New("invalid Kafka CA")}
  cfg.RootCAs=roots
 }
 if (cert=="")!=(key==""){return nil,errors.New("Kafka client certificate and key must be paired")}
 if cert!=""{pair,err:=tls.LoadX509KeyPair(cert,key);if err!=nil{return nil,err};cfg.Certificates=[]tls.Certificate{pair}}
 opts:=[]kgo.Opt{kgo.DialTLSConfig(cfg)}
 if mode=="SASL_SSL"{
  if user==""||password==""{return nil,errors.New("Kafka SASL credentials required")}
  opts=append(opts,kgo.SASL(scram.Auth{User:user,Pass:password}.AsSha512Mechanism()))
 }else if user!=""||password!=""{return nil,errors.New("SASL credentials require SASL_SSL")}
 return opts,nil
}
