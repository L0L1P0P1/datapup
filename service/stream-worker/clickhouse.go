package main

import (
	"context"
	"log/slog"
	"net"
	"os"
	"sync/atomic"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
)

type DB struct {
	conn clickhouse.Conn
}

func (d *DB) Close() error {
	return d.conn.Close()
}

type EnrichedEvent struct {
	Timestamp    time.Time       `json:"timestamp"`
	Service      string          `json:"service"`
	Level        string          `json:"level"`
	Message      string          `json:"message"`
	LatencyMs    uint32          `json:"latency_ms"`
	FlagSnapshot map[string]bool `json:"flag_snapshot"`
}

func (d *DB) InsertLogs(ctx context.Context, events []EnrichedEvent) error {
	if len(events) == 0 {
		return nil
	}

	batch, err := d.conn.PrepareBatch(ctx, "INSERT INTO events (timestamp, service, level, message, latency_ms, flag_snapshot)")
	if err != nil {
		return err
	}
	defer batch.Close()

	emptyFlags := map[string]bool{}
	for _, ev := range events {
		flags := ev.FlagSnapshot
		if flags == nil {
			flags = emptyFlags
		}
		if err := batch.Append(ev.Timestamp, ev.Service, ev.Level, ev.Message, ev.LatencyMs, flags); err != nil {
			return err
		}
	}

	return batch.Send()
}

var dialCount atomic.Uint64

func initializeClickhouse(ctx context.Context, addr, database, username, password string) (*DB, error) {
	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{addr},
		Auth: clickhouse.Auth{
			Database: database,
			Username: username,
			Password: password,
		},
		DialContext: func(ctx context.Context, addr string) (net.Conn, error) {
			dialCount.Add(1)
			var d net.Dialer
			return d.DialContext(ctx, "tcp", addr)
		},
		Logger: slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		})),
		Settings: clickhouse.Settings{
			"max_execution_time": 60,
		},
		Compression: &clickhouse.Compression{
			Method: clickhouse.CompressionLZ4,
		},
		DialTimeout:          30 * time.Second,
		MaxOpenConns:         5,
		MaxIdleConns:         5,
		ConnMaxLifetime:      10 * time.Minute,
		ConnOpenStrategy:     clickhouse.ConnOpenInOrder,
		BlockBufferSize:      10,
		MaxCompressionBuffer: 10240,
		ClientInfo: clickhouse.ClientInfo{
			Products: []struct {
				Name    string
				Version string
			}{
				{Name: "my-app", Version: "0.1"},
			},
		},
	})

	if err != nil {
		return nil, err
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := conn.Ping(pingCtx); err != nil {
		_ = conn.Close()
		return nil, err
	}

	return &DB{conn}, nil
}
