package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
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
	api_addr := getEnv("API_ADDR", "10.131.96.30:8765")
	rps, err := strconv.Atoi(getEnv("RPS", "50"))

	if err != nil {
		fmt.Println("invalid RPS", os.Getenv("RPS"))
	}

	ticker := time.NewTicker(time.Second / time.Duration(rps))
	defer ticker.Stop()

	client := &http.Client{Timeout: 2 * time.Second}
	url := "http://" + api_addr + "/events"

	for range ticker.C {
		latency := rand.Intn(100) + 13
		event := Event{
			Service:   "checkout-api",
			Level:     "INFO",
			Message:   "salam",
			LatencyMs: uint32(latency),
		}
		payload, err := json.Marshal(event)
		if err != nil {
			panic("salam")
		}

		resp, err := client.Post(url, "application/json", bytes.NewReader(payload))
		if err != nil {
			fmt.Println("request failed:", err)
			continue
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusAccepted {
			fmt.Println("unexpected status:", resp.Status)
		}
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
