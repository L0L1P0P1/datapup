package main

import (
	"github.com/joho/godotenv"
	"github.com/twmb/franz-go/pkg/kgo"
	"log"
	"os"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using environment / defaults")
	}
	kafkaAddr := getEnv("KAFKA_ADDR", "10.131.96.10:9092")
	kafkaClient, err := kgo.NewClient(
		kgo.SeedBrokers(kafkaAddr),
		kgo.DefaultProduceTopic("raw-logs"),
	)
	if err != nil {
		log.Fatalf("kafka init error: %v", err)
	}
	defer kafkaClient.Close()

}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
