package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/twmb/franz-go/pkg/kgo"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using environment / defaults")
	}
	kafkaAddr := getEnv("KAFKA_ADDR", "10.131.96.10:9092")
	clickhouseAddr := getEnv("CLICKHOUSE_ADDR", "10.131.96.20:9000")
	kafka, err := kgo.NewClient(
		kgo.SeedBrokers(kafkaAddr),
		kgo.ConsumeTopics("raw-logs"),
		kgo.ConsumerGroup("datapup-stream-worker"),
		kgo.DisableAutoCommit(),
	)
	if err != nil {
		log.Fatalf("kafka init error: %v", err)
	}
	defer kafka.Close()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	k := KafkaClient{kafka}
	c, err := InitializeClickhouse(ctx, clickhouseAddr, "logs", "default", "")

	if err != nil {
		panic(err)
	}

	go func(ctx context.Context) {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				k.CommitOffsets(ctx)
				log.Println("mark commited to kafka")
			case <-ctx.Done():
				k.CommitOffsets(ctx)
				stop()
			}
		}
	}(ctx)

	for {
		batch, err := k.FetchBatch(ctx, 500)
		if err != nil {
			log.Println("failed to fetch batch")
		}
		if err := c.InsertLogs(ctx, batch.Events); err != nil {
			log.Println("failed to insert batch")
		}
		batch.MarkCommit()
		log.Println("batch put in clickhouse, marked")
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
