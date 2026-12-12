package dispatchrpc
import(
 "crypto/tls"
 "crypto/x509"
 "errors"
 "os"
 "google.golang.org/grpc/credentials"
)
// LoadMTLS verifies a private CA and requires client certificates on gateways.
// Server name is verified against the dial target by grpc-go.
func LoadMTLS(ca,cert,key string,server bool)(credentials.TransportCredentials,error){
 if ca==""||cert==""||key==""{return nil,errors.New("all three mTLS files are required")}
 root,err:=os.ReadFile(ca);if err!=nil{return nil,err}
 pool:=x509.NewCertPool();if !pool.AppendCertsFromPEM(root){return nil,errors.New("invalid CA")}
 pair,err:=tls.LoadX509KeyPair(cert,key);if err!=nil{return nil,err}
 c:=&tls.Config{MinVersion:tls.VersionTLS13,Certificates:[]tls.Certificate{pair},RootCAs:pool}
 if server{c.ClientCAs=pool;c.ClientAuth=tls.RequireAndVerifyClientCert}
 return credentials.NewTLS(c),nil
}
