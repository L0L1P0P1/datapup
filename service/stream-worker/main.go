package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/twmb/franz-go/pkg/kgo"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using environment / defaults")
	}
	kafkaAddr := getEnv("KAFKA_ADDR", "10.131.96.10:9092")
	clickhouseAddr := getEnv("CLICKHOUSE_ADDR", "10.131.96.20:8123")
	kafka, err := kgo.NewClient(
		kgo.SeedBrokers(kafkaAddr),
		kgo.ConsumeTopics("raw-logs"),
		kgo.ConsumerGroup("datapup-stream-api"),
		kgo.DisableAutoCommit(),
	)
	if err != nil {
		log.Fatalf("kafka init error: %v", err)
	}
	defer kafka.Close()

	ctx := context.Background()
	k := KafkaClient{kafka}
	c, err := InitializeClickhouse(ctx, clickhouseAddr, "logs", "default", "")

	if err != nil {
		panic(err)
	}

	for {
		batch, err := k.FetchBatch(ctx, 500)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
		}
	}

}

type EnrichedEvent struct {
	Timestamp    time.Time       `json:"timestamp"`
	Service      string          `json:"service"`
	Level        string          `json:"level"`
	Message      string          `json:"message"`
	LatencyMs    uint32          `json:"latency_ms"`
	FlagSnapshot map[string]bool `json:"flag_snapshot"`
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
