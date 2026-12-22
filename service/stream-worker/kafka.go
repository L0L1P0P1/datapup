package main

import (
	"github.com/twmb/franz-go/pkg/kgo"
)

type kafkaClient struct {
	client *kgo.Client
}

func (k *kafkaClient) FetchBatch()
