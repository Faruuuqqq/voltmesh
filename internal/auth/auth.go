package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/argon2"
	"time"
)

type User struct {
	Email string `json:"email"`
	Name  string `json:"name"`
	Org   string `json:"org"`
	Role  string `json:"role"`
	Site  string `json:"site"`
	jwt.RegisteredClaims
}

func ID() string { b := make([]byte, 16); rand.Read(b); return hex.EncodeToString(b) }
func Hash(p string) []byte {
	salt := make([]byte, 16)
	rand.Read(salt)
	return append(salt, argon2.IDKey([]byte(p), salt, 2, 32*1024, 2, 32)...)
}
func Match(hash []byte, p string) bool {
	return len(hash) == 48 && hmac.Equal(hash[16:], argon2.IDKey([]byte(p), hash[:16], 2, 32*1024, 2, 32))
}
func Device(id, secret string) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte("device/" + id))
	return hex.EncodeToString(m.Sum(nil))[:40]
}
func Digest(s string) []byte { v := sha256.Sum256([]byte(s)); return v[:] }
func (u User) Sign(key []byte) (string, error) {
	ttl:=60*time.Minute
 if u.ID!=""{ttl=15*time.Minute}
 u.ExpiresAt = jwt.NewNumericDate(time.Now().Add(ttl))
 u.IssuedAt=jwt.NewNumericDate(time.Now())
	return jwt.NewWithClaims(jwt.SigningMethodHS256, u).SignedString(key)
}
func Parse(token string, key []byte) (User, error) {
	var u User
	_, e := jwt.ParseWithClaims(token, &u, func(*jwt.Token) (any, error) { return key, nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	return u, e
}

var sites = []string{"JKT", "BDG", "SBY", "DPS", "YGY"}

func Station(n int) string { return fmt.Sprintf("CS-%s-%03d", sites[(n-1)%len(sites)], n) }
func Watts(n, e int) int   { return []int{7000, 11000, 22000, 60000}[(n+e)%4] }
