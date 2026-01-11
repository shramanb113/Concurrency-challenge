# 🚀 Go Concurrency Mastery: The 6-Challenge Roadmap

This repository contains my solutions to 6 progressive challenges designed to master Go's concurrency primitives. I moved from basic thread safety to building production-grade architectural patterns.

---

## 🏗️ Challenge 1: The Safe Counter (Mutexes)

- **Concept:** Shared State & Memory Protection.
- **Problem:** Preventing race conditions with 1,000 concurrent workers.
- **Key Tool:** `sync.Mutex`.

## 🧵 Challenge 2: The Worker Pool (Pipelines)

- **Concept:** Load Balancing & Resource Management.
- **Problem:** Processing 100 heavy tasks using only 5 active workers.
- **Key Tool:** Buffered Channels + `sync.WaitGroup`.

## 📡 Challenge 3: The Stock Ticker (Broadcast)

- **Concept:** Fan-Out & Non-Blocking Communication.
- **Problem:** Sending updates to multiple subscribers without letting a slow subscriber hang the system.
- **Key Tool:** `select` with `default`.

## 🛑 Challenge 4: The Database Migrator (Graceful Shutdown)

- **Concept:** Reliability & Context.
- **Problem:** Ensuring "inflight" tasks finish safely when a shutdown signal is received.
- **Key Tool:** `context.WithTimeout`.

## 💓 Challenge 5: The Heartbeat Monitor (Health Checks)

- **Concept:** Detecting Silence (The Deadman's Switch).
- **Problem:** Alerting the system if a background worker freezes for more than 800ms.
- **Key Tool:** `time.Ticker` + `time.After`.

## ⏳ Challenge 6: The API Rate Limiter (Token Bucket)

- **Concept:** Traffic Control & Burst Management.
- **Problem:** Limiting requests to 5/sec while allowing an initial "burst" of 3 instant requests.
- **Key Tool:** Buffered Channels + Tickers.

---

### ✅ Skills Acquired

- Preventing Data Races
- Orchestrating Goroutines
- Managing Context Life-cycles
- Implementing Non-blocking Channel patterns
- Building Self-healing System Monitors
