package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/valkey-io/valkey-go"
	"net/http"
	"time"
)

type Handler struct {
	valkeyClient  valkey.Client
	kafkaProducer *kgo.Client
}

func NewHandler(v valkey.Client, k *kgo.Client) *Handler {
	return &Handler{v, k}
}

func (h *Handler) publish(ctx context.Context, topic string, payload []byte) error {
	record := &kgo.Record{
		Topic: topic,
		Value: payload,
	}
	return h.kafkaProducer.ProduceSync(ctx, record).FirstErr()
}

type Event struct {
	Service   string `json:"service"`
	Level     string `json:"level"`
	Message   string `json:"message"`
	LatencyMs uint32 `json:"latency_ms"`
}

func (h *Handler) getFlags(ctx context.Context, names []string) (map[string]bool, error) {
	snapshot := make(map[string]bool, len(names))
	for _, name := range names {
		val, err := h.valkeyClient.Do(
			ctx,
			h.valkeyClient.B().Hget().Key("flag:"+name).Field("enabled").Build(),
		).ToString()
		if err != nil {
			snapshot[name] = false
			continue
		}
		snapshot[name] = (val == "true")
	}
	return snapshot, nil
}

type EnrichedEvent struct {
	Timestamp    time.Time       `json:"timestamp"`
	Service      string          `json:"service"`
	Level        string          `json:"level"`
	Message      string          `json:"message"`
	LatencyMs    uint32          `json:"latency_ms"`
	FlagSnapshot map[string]bool `json:"flag_snapshot"`
}

func (h *Handler) Events(w http.ResponseWriter, r *http.Request) {
	var event Event
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	flags, err := h.getFlags(r.Context(), []string{"no_checkout"})
	if err != nil {
		http.Error(w, "problem with valkey", http.StatusInternalServerError)
		return
	}

	// 1. Apply feature flag behavior
	if flags["no_checkout"] && event.Service == "checkout-api" {
		event.Level = "ERROR"
		event.Message = "checkout disabled by feature flag"
		event.LatencyMs += 300
	}

	// 2. Build the enriched event (matches ClickHouse schema)
	enriched := EnrichedEvent{
		Timestamp:    time.Now().UTC(),
		Service:      event.Service,
		Level:        event.Level,
		Message:      event.Message,
		LatencyMs:    event.LatencyMs,
		FlagSnapshot: flags,
	}

	payload, err := json.Marshal(enriched)
	if err != nil {
		http.Error(w, "failed to encode event", http.StatusInternalServerError)
		return
	}

	// 3. Produce to Redpanda (raw-logs topic)
	// Replace this with your Kafka client's produce call (franz-go, kafka-go, etc.)
	if err := h.publish(r.Context(), "raw-logs", payload); err != nil {
		http.Error(w, "failed to publish event", http.StatusInternalServerError)
		return
	}

	// 4. Respond to loadgen
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	w.Write(payload)
}

func (h *Handler) SetFlag(w http.ResponseWriter, r *http.Request) {
	flag := r.PathValue("flag")
	if flag == "" {
		http.Error(w, "missing flag name", http.StatusBadRequest)
		return
	}

	err := h.valkeyClient.Do(
		r.Context(),
		h.valkeyClient.B().Hset().Key("flag:"+flag).FieldValue().
			FieldValue("enabled", "true").Build(),
	).Error()
	if err != nil {
		http.Error(w, "failed to set flag", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"flag":%q,"enabled":true}`, flag)
}

func (h *Handler) GetFlags(w http.ResponseWriter, r *http.Request) {
	flags, err := h.getFlags(r.Context(), []string{"no_checkout"})
	if err != nil {
		http.Error(w, "problem with valkey", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(flags); err != nil {
		http.Error(w, "failed to encode flags", http.StatusInternalServerError)
		return
	}
}
