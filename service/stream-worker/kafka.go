package main

import (
	"context"
	"encoding/json"
	"log"

	"github.com/twmb/franz-go/pkg/kgo"
)

type KafkaClient struct {
	client *kgo.Client
}

type FetchedBatch struct {
	Events     []EnrichedEvent
	MarkCommit func()
}

func (k *KafkaClient) FetchBatch(ctx context.Context, max_p int) (FetchedBatch, error) {
	recs := k.client.PollRecords(ctx, max_p)

	if err := recs.Err(); err != nil {
		return FetchedBatch{}, err
	}

	batch := recs.Records()
	events := make([]EnrichedEvent, 0, len(batch))

	for _, r := range batch {
		var event EnrichedEvent

		// NOTE needs to change since one bad record will prevent any progress
		if err := json.Unmarshal(r.Value, &event); err != nil {
			log.Println("couldnt unmarshal")
			return FetchedBatch{}, err
		}

		events = append(events, event)
	}
	mark := func() {
		if len(batch) > 0 {
			k.client.MarkCommitRecords(batch...)
		}
	}

	return FetchedBatch{events, mark}, nil
}

func (k *KafkaClient) CommitOffsets(ctx context.Context) error {
	return k.client.CommitMarkedOffsets(ctx)
}
