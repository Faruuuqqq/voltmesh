package config

import (
	"log"
	"os"
	"strconv"
)

func Env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
func Num(k string, d, lo, hi int) int {
	n, e := strconv.Atoi(Env(k, strconv.Itoa(d)))
	if e != nil || n < lo || n > hi {
		log.Fatal("invalid ", k)
	}
	return n
}
func Secret(k string) string {
	v := Env(k, "")
	if len(v) < 16 {
		log.Fatal(k, " must be at least 16 characters")
	}
	return v
}
