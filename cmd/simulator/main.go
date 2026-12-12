package main

import (
	"chargegrid/internal/config"
	"chargegrid/internal/simulator"
	"context"
	"log"
)

func main() {
	log.Fatal(simulator.Run(context.Background(), simulator.Config{URL: config.Env("GATEWAY", "ws://localhost:8080/ocpp"), File: config.Env("SIM_DB", "data/fleet.db"), Secret: config.Secret("DEVICE_SECRET"), Control: config.Secret("SIM_KEY"), Address: config.Env("SIM_ADDRESS", "127.0.0.1:8091"), Count: config.Num("STATIONS", 100, 1, 10000), Seed: config.Num("SEED", 42, 0, 100000), Interval: config.Num("METER_SECONDS", 5, 1, 300), Ratio: config.Num("ACTIVE_PERCENT", 60, 0, 100)}))
}
