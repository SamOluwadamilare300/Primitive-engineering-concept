
# Go Systems Engineering Concepts

**Master the foundations of infrastructure engineering using Go’s standard library.**

This repository contains **31 complete, runnable Go programs** that illustrate **core systems and distributed engineering concepts**.
The goal is to help engineers **understand how infrastructure works at a low level** — without relying on frameworks, third-party libraries, or hidden abstractions.

> “This is Go as a systems language, not as a framework glue.”

---

## 🚀 Why this repository exists

Most tutorials teach **syntax** or **framework usage**, but real systems engineering is about **primitives**:

* Scheduling and time control
* Concurrency and worker orchestration
* Failure handling and graceful shutdowns
* Resource isolation and backpressure
* Observability, retries, and idempotency

This repo **breaks down these primitives**, demonstrates them with real code, and explains **what happens technically under the hood**.

---

## 📚 What’s inside

### Concepts covered (31 programs)

1. Cron-style scheduling (repeating jobs)
2. One-shot delayed execution
3. Exponential backoff retry
4. Bounded worker pool
5. Graceful shutdown (SIGTERM-aware)
6. Rate limiting (token bucket)
7. Timeout enforcement
8. Fan-out / fan-in concurrency
9. In-memory queues
10. Load shedding / fast rejection
11. Circuit breaker (minimal)
12. State machine
13. Leader election (single process)
14. Health check endpoint
15. Heartbeats
16. Event loop / reactor pattern
17. Memory allocation awareness
18. Context propagation across layers
19. Stateful circuit breaker
20. Bulkhead isolation
21. Deduplication / idempotency
22. Watchers / subscriptions
23. Consensus thinking (single node simulation)
24. Lock-free atomic counters
25. Snapshot & restore
26. Stream processing pipeline
27. Deterministic concurrency testing
28. Priority queue scheduler
29. Raw TCP server
30. Backpressure propagation
31. Full cron + lifecycle pattern (capstone)

> Each program is **runnable independently**, includes comments, and explains **what happens technically**.

---

## ⚙️ How to use

1. Clone the repository:

```bash
git clone https://github.com/yourusername/go-systems-concepts.git
cd go-systems-concepts
```

2. Navigate to a concept folder:

```bash
cd 01-cron-scheduling
```

3. Run the program:

```bash
go run main.go
```

4. Observe logs and outputs.

> Tip: Open multiple programs in different terminals to see concurrency and coordination patterns in action.

---

## 🧠 Learning goals

* Understand **Go primitives**: goroutines, channels, context, timers, and sync primitives.
* Learn **infra-grade patterns** without frameworks.
* Build intuition for **distributed systems**, **schedulers**, **workers**, and **control-plane logic**.
* Be able to reason about **failure modes, backpressure, and safe shutdowns**.

This is **not a Go syntax tutorial** — it is **engineering thinking in code**.

---

## 🔧 Recommended workflow

1. Start with basic scheduling (#1–#5).
2. Progress to concurrency (#6–#10).
3. Explore resilience patterns (#11–#20).
4. Finish with distributed and system-level concepts (#21–#31).

> Treat each program as a **hands-on mental model** for real infra.

---

## 📖 References & Inspiration

* Go standard library: `time`, `context`, `sync`, `net`, `os`, `container/heap`
* Kubernetes controllers and schedulers
* etcd, Prometheus, Terraform, Docker, Go-based infrastructure
* Classic distributed systems literature: *Designing Data-Intensive Applications* by Martin Kleppmann

---

## ⚠️ Notes

* All code uses **Go standard library only**.
* No frameworks, no third-party dependencies.
* Focus is **technical understanding**, not production-ready features.
* You are encouraged to experiment: add logs, break goroutines, simulate failures.

---

## 📜 License

MIT License – feel free to use, modify, and share.

