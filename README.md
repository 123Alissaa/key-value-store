## Benchmark Results

Measured on localhost with 20 concurrent workers, 5000 ops each.
All nodes running on the same machine — network latency is near-zero,
so these numbers represent protocol + routing overhead, not network costs.

### Throughput

| Configuration           | ops/sec | notes                                         |
|-------------------------|---------|-----------------------------------------------|
| 1-node direct (SET)     | 10,101  | baseline — pure in-memory, one TCP hop        |
| 3-node via proxy (SET)  |  3,832  | 2x TCP hops (client→proxy→node) adds latency  |
| 3-node + replica (SET)  |    359  | fresh TCP conn per replication — see note     |
| 1-node direct (GET)     |    813  | read contention from 20 concurrent goroutines |
| 3-node via proxy (GET)  |    429  | proxy hop overhead on reads                   |
| replica reads (GET)     | 21,707  | fastest — zero write contention on replica    |

### Key observations

**Consistent hashing overhead:** routing through the proxy costs ~60% throughput
vs direct node access (10,101 → 3,832 ops/sec). This is entirely TCP connection
overhead — each request opens two connections instead of one. A connection pool
would recover most of this.

**Replication bottleneck:** the 359 ops/sec replication number reflects our
implementation opening a fresh TCP connection per replicated write. Real Redis
keeps a persistent replication stream to its replica. This is a known limitation
of this implementation and the correct fix is a persistent replica connection.

**Replica read scaling:** at 21,707 ops/sec, read replicas are the clear
performance win. Because replicas handle zero writes, there's no mutex
contention — reads never block each other. This is why read replicas are
the standard horizontal scaling strategy for read-heavy workloads.

### CAP tradeoff

This system is AP (Available + Partition tolerant). We use async replication,
meaning the primary replies OK before the replica has the data. During the
replication window (measured at <5ms on localhost), a read from the replica
may return stale data. We chose availability over consistency — the same
tradeoff made by Redis, Cassandra, and DynamoDB in their default configurations.