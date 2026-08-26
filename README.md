# distributedsystems-labs

Hands-on Go implementations of the concepts from **[Understanding Distributed Systems](https://understandingdistributed.systems/)** by Roberto Vitillo. Each folder is a self-contained mini-project that maps to a chapter or theme in the book, meant to be run, broken, and poked at rather than just read.

## Why

The book covers a lot of ground — networking, coordination, replication, resiliency, scalability — but reading about a circuit breaker and watching one trip under real network chaos are very different experiences. This repo is a personal lab for closing that gap using Go's concurrency primitives (goroutines, channels) and its standard library.

## Structure

\`\`\`
distributedsystems-labs/
  01-rpc/                 # TCP echo server, custom RPC framing, then gRPC comparison
  02-reliable-links/      # Simulated packet loss, retries with backoff + jitter, idempotency
  03-logical-clocks/      # Lamport timestamps, vector clocks, causality violations
  04-raft-kv/             # Leader election + Raft-backed replicated key-value store
  05-replication/         # Primary-replica setup, consistency models, staleness under partition
  06-consistent-hashing/  # Sharded KV store with virtual nodes
  07-circuit-breaker/     # Open/half-open/closed states, timeouts, bulkheads, retry budgets
  08-load-balancer/       # Round robin, least-connections, power-of-two-choices, health checks
  09-observability/       # Prometheus metrics, SLIs/SLOs, OpenTelemetry tracing
\`\`\`

Each folder contains:
- \`main.go\` — runnable with multiple instances, e.g. \`go run . --port=8001\`
- \`README.md\` — which book chapter/concept it maps to, and what failure mode it's designed to expose
- Tests where the concept lends itself to one (e.g. vector clock ordering, consistent hashing distribution)

## Progress

- [ ] 01 - RPC fundamentals
- [ ] 02 - Reliable links
- [ ] 03 - Logical clocks
- [ ] 04 - Raft-backed KV store
- [ ] 05 - Replication & consistency
- [ ] 06 - Consistent hashing
- [ ] 07 - Circuit breaker & resiliency
- [ ] 08 - Load balancing
- [ ] 09 - Observability

## Reference

- Roberto Vitillo, *Understanding Distributed Systems* — [understandingdistributed.systems](https://understandingdistributed.systems/)
