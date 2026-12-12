// Package coordination contains optional Redis coordination. PostgreSQL remains
// authoritative for gateway ownership and all business transactions.
package coordination

import (
 "context"
 "crypto/sha256"
 "fmt"
 "time"

 "github.com/redis/go-redis/v9"
)

type Limiter struct { client *redis.Client }

func New(address string) (*Limiter,error) {
 options,err:=redis.ParseURL(address)
 if err!=nil {return nil,err}
 options.DialTimeout=300*time.Millisecond
 options.ReadTimeout=300*time.Millisecond
 options.WriteTimeout=300*time.Millisecond
 options.ContextTimeoutEnabled=true
 options.MaxRetries=-1
 return &Limiter{client:redis.NewClient(options)},nil
}
func (l *Limiter) Close() error {return l.client.Close()}

// Increment and set expiry atomically, including the first request in a window.
// Hash the identity to avoid writing raw email addresses or IPs into Redis keys.
var increment = redis.NewScript(`local n=redis.call('INCR',KEYS[1])
 if n==1 then redis.call('PEXPIRE',KEYS[1],ARGV[1]) end
 return n`)

func (l *Limiter) Allow(ctx context.Context, identity string, maximum int, window time.Duration) (bool,error) {
 if maximum<1 || window<time.Millisecond {return false,fmt.Errorf("invalid rate limit")}
 ctx,cancel:=context.WithTimeout(ctx,400*time.Millisecond)
 defer cancel()
 key:=fmt.Sprintf("voltmesh:rate:%x",sha256.Sum256([]byte(identity)))
 n,err:=increment.Run(ctx,l.client,[]string{key},window.Milliseconds()).Int64()
 return n<=int64(maximum),err
}
