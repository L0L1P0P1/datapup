CREATE DATABASE IF NOT EXISTS logs;

CREATE TABLE IF NOT EXISTS logs.events (
    timestamp     DateTime64(3),
    service       LowCardinality(String),
    level         LowCardinality(String),
    message       String,
    latency_ms    UInt32,
    flag_snapshot Map(String, Bool)
) ENGINE = MergeTree()
PARTITION BY toYYYYMMDD(timestamp)
ORDER BY (service, level, timestamp)
TTL toDateTime(timestamp) + INTERVAL 7 DAY;
