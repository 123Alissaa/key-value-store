# Distributed Key-Value Store

A Redis-compatible distributed key-value store built from scratch in Go.
Three-node cluster with consistent hashing, async replication, and AOF
crash recovery. Speaks the RESP protocol — works with any Redis client.

## Live Demo

```bash
# Install flyctl from fly.io, then run:
flyctl proxy 6380:6379 --app kvproxy

# In a new terminal:
redis-cli -p 6380 ping          # → PONG
redis-cli -p 6380 set name alice  # → OK
redis-cli -p 6380 get name      # → "alice"
```

## Architecture

```
                    ┌──────────────────────────────────┐
redis-cli ─────────▶│          Proxy  :6379            │
                    │     consistent hash router        │
                    └───────┬─────────┬────────┬───────┘
                            │         │        │
                   ┌────────▼──┐ ┌────▼───┐ ┌─▼───────┐
                   │  node-A   │ │ node-B  │ │ node-C  │
                   │  :7001    │ │  :7002  │ │  :7003  │
                   └────────┬──┘ └────┬───┘ └─┬───────┘
                            │         │        │
                   ┌────────▼──┐ ┌────▼───┐ ┌─▼───────┐
                   │replica-A  │ │replica-B│ │replica-C│
                   │  :7004    │ │  :7005  │ │  :7006  │
                   └───────────┘ └─────────┘ └─────────┘
```

Each write goes to the correct primary node via consistent hashing.
The primary persists the write to its AOF log, replies OK to the client,
then asynchronously forwards the write to its replica.

## Benchmark Results

20 concurrent workers, 5000 ops each, measured on localhost.

| Configuration           | ops/sec | notes                                      |
|-------------------------|---------|--------------------------------------------|
| 1-node direct (SET)     |  10,101 | baseline — pure in-memory, one TCP hop     |
| 3-node via proxy (SET)  |   3,832 | 2x TCP hops, consistent hash routing       |
| 3-node + replica (SET)  |     359 | fresh conn per replication (see tradeoffs) |
| 1-node direct (GET)     |     813 | read contention across 20 goroutines       |
| 3-node via proxy (GET)  |     429 | proxy hop overhead                         |
| replica reads (GET)     |  21,707 | zero write contention — fastest config     |

## Features

- **RESP protocol** — compatible with redis-cli and any Redis client library.
  Any language that has a Redis client can talk to this server with zero changes.
- **Consistent hashing** — 150 virtual nodes per physical node. Adding a 4th
  node reshuffles ~25% of keys vs ~75% with modular hashing. Measured across
  10,000 keys.
- **AOF persistence** — every write command logged to disk before
  acknowledging the client. On startup, the log is replayed to restore
  full state. Survives crashes with at most 100ms of data loss.
- **Active + lazy TTL expiry** — background goroutine sweeps for expired
  keys every 100ms. Lazy check on every read catches anything the sweeper
  missed. Same dual-strategy used by real Redis.
- **Async replication** — primary replies OK before replica confirms,
  achieving higher write throughput at the cost of eventual consistency.
  Replication lag measured at under 5ms on localhost.

## Running Locally

```bash
# Start three primary nodes
PORT=7001 AOF=aof-a.log REPLICA=localhost:7004 go run .
PORT=7002 AOF=aof-b.log REPLICA=localhost:7005 go run .
PORT=7003 AOF=aof-c.log REPLICA=localhost:7006 go run .

# Start three replicas
PORT=7004 AOF=aof-ra.log go run .
PORT=7005 AOF=aof-rb.log go run .
PORT=7006 AOF=aof-rc.log go run .

# Start the proxy
go run cmd/proxy/main.go

# Connect with any Redis client
redis-cli ping
redis-cli set name alice
redis-cli get name
```

## Running Tests

```bash
go test ./...
```

Key test: `TestReshuffling_ConsistentVsModular` measures exactly how many
keys move when a 4th node is added. Output:

```
Keys moved with consistent hashing: 2509 / 10000 (25.1%)
Keys moved with modular hashing:    7498 / 10000 (75.0%)
```

## Design Decisions

**Why consistent hashing over modular hashing?**
Modular hashing (`hash(key) % N`) requires reshuffling ~75% of keys when
adding a node. Consistent hashing with virtual nodes reshuffles ~25%.
For a cluster serving millions of keys, that's the difference between
a live rebalance and a multi-hour migration window. The 150 virtual nodes
per physical node gives an even distribution — measured at 33/32/35%
across three nodes for 10,000 keys.

**Why async replication?**
Synchronous replication requires every write to wait for the replica to
confirm before replying OK. At 5ms replication lag, that's a 5ms tax on
every single write. We chose availability over consistency — the same
tradeoff Redis, Cassandra, and DynamoDB make by default.

**Why AOF over snapshots?**
Snapshots fork the process and write a point-in-time copy of all data.
Simpler to restore, but you lose all writes since the last snapshot on
crash. AOF logs every command — worst case you lose the last 100ms of
writes (one active expiry cycle). The tradeoff: AOF files grow unbounded
without compaction.

**Known limitations**
- Replication opens a fresh TCP connection per write. A persistent
  replication stream would recover most of the throughput gap shown
  in benchmarks. This is the correct next step.
- No automatic failover. If a primary dies, its keys are unavailable
  until manually restarted. A production system would use a consensus
  protocol (Raft, Paxos) to elect a new primary automatically.
- AOF grows unbounded — no log compaction implemented. Real Redis
  handles this with AOF rewriting, which compacts the log to just
  the current state periodically.

## CAP Theorem

This system is **AP** (Available + Partition tolerant).

During a network partition, nodes continue serving requests independently.
Reads from replicas may return stale data during the replication window
(under 5ms on localhost, 50-200ms across data centers). We do not
guarantee linearizability. If your use case requires it, switch to
synchronous replication and accept the write latency cost.

This is the same tradeoff made by Redis Cluster, Cassandra, and DynamoDB
in their default configurations.

## Tech Stack

Go · TCP sockets · RESP protocol · consistent hashing · virtual nodes ·
AOF persistence · async replication · Docker · fly.io