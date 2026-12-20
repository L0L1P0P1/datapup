package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/joho/godotenv"
	"math/rand"
	"net/http"
	"os"
	"time"
)

type Event struct {
	Service   string `json:"service"`
	Level     string `json:"level"`
	Message   string `json:"message"`
	LatencyMs uint32 `json:"latency_ms"`
}

func main() {
	if err := godotenv.Load(); err != nil {
		fmt.Println("no .env file found, using environment / defaults")
	}
	api_addr := getEnv("api_addr", "10.131.96.30:8765")

	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()

	done := make(chan struct{})
	for {
		latency := (rand.Int() % 100) + 13
		event := Event{
			Service:   "checkout-api",
			Level:     "",
			Message:   "salam",
			LatencyMs: uint32(latency),
		}
		payload, err := json.Marshal(event)
		if err != nil {
			panic("salam")
		}

		select {
		case <-ticker.C:
			http.NewRequestWithContext(context.Background(),
				"GET",
				"http://"+api_addr,
				bytes.NewReader(payload),
			)
		case <-done:
			fmt.Println("bye")
		}
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
