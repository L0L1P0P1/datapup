package main

import (
	"encoding/json"
	"fmt"
	"github.com/joho/godotenv"
	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/valkey-io/valkey-go"
	"log"
	"net/http"
	"os"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using environment / defaults")
	}
	valkeyAddr := getEnv("VALKEY_ADDR", "10.131.96.20:6379")
	kafkaAddr := getEnv("KAFKA_ADDR", "10.131.96.10:9092")
	listenAddr := getEnv("LISTEN_ADDR", "0.0.0.0:8765")

	valkeyClient, err := valkey.NewClient(valkey.ClientOption{
		InitAddress: []string{valkeyAddr},
	})
	if err != nil {
		log.Fatalf("valkey init error: %v", err)
	}
	defer valkeyClient.Close()

	kafkaClient, err := kgo.NewClient(
		kgo.SeedBrokers(kafkaAddr),
		kgo.DefaultProduceTopic("raw-logs"),
	)
	if err != nil {
		log.Fatalf("kafka init error: %v", err)
	}
	defer kafkaClient.Close()

	handler := NewHandler(valkeyClient, kafkaClient)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/ping", func(w http.ResponseWriter, r *http.Request) {
		type pong struct {
			Pong string `json:"pong"`
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(pong{Pong: "shoombool"}); err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
	})

	// Feature flags (Valkey)
	mux.HandleFunc("GET /flags", handler.GetFlags)
	mux.HandleFunc("PUT /flags/{flag}", handler.SetFlag)
	mux.HandleFunc("POST /events", handler.Events)

	server := &http.Server{
		Addr:    listenAddr,
		Handler: mux,
	}

	fmt.Println("api-01 listening on :8765")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
