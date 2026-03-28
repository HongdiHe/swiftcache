<h1 align="center">SwiftCache</h1>

<p align="center">
  <em>Distributed LRU cache built from scratch in Go — 7 ns reads, zero allocation, consistent hashing</em>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.19+-00ADD8?style=for-the-badge&logo=go&logoColor=white" />
  <img src="https://img.shields.io/badge/LRU_Get-7ns/op-brightgreen?style=for-the-badge" />
  <img src="https://img.shields.io/badge/Protobuf-v3-4285F4?style=for-the-badge&logo=google&logoColor=white" />
  <img src="https://img.shields.io/badge/License-MIT-green?style=for-the-badge" />
</p>

<p align="center">
  <img src="docs/images/banner.svg" alt="SwiftCache Banner" width="920" />
</p>

<p align="center">
  <a href="#-why">Why</a> •
  <a href="#-quick-start">Quick Start</a> •
  <a href="#-architecture">Architecture</a> •
  <a href="#-7-day-progressive-build">7-Day Build</a> •
  <a href="#-benchmarks">Benchmarks</a> •
  <a href="#-中文说明">中文说明</a>
</p>

---

## 💡 Why

In AI applications, LLM API calls are expensive (~$0.01/call) and slow (~2-5s). For identical or near-identical inputs, returning cached results instead of re-calling the LLM can reduce both latency and cost dramatically.

SwiftCache sits as an **L1 hot-path cache** between your application and Redis. Here's the cache hierarchy:

```mermaid
flowchart TD
    classDef hotPath fill:#dcfce7,stroke:#22c55e,stroke-width:2px,color:#000
    classDef warmPath fill:#fef3c7,stroke:#f59e0b,stroke-width:2px,color:#000
    classDef coldPath fill:#fee2e2,stroke:#ef4444,stroke-width:2px,color:#000
    classDef success fill:#d1fae5,stroke:#10b981,stroke-width:2px,color:#000

    REQ["🔵 Client Request"]

    subgraph L1["⚡ L1: SwiftCache (7ns)"]
        L1_CHECK["Check Local LRU Cache"]
        L1_HIT["✅ HIT<br/>Return Instantly"]
    end

    subgraph L2["🟡 L2: Redis (~1ms)"]
        L2_CHECK["Check Redis"]
        L2_HIT["✅ HIT<br/>Return + Populate L1"]
    end

    subgraph L3["🔴 L3: LLM API (~3s)"]
        L3_CALL["Call LLM API"]
        L3_RESULT["Result<br/>Populate Redis + L1"]
    end

    REQ --> L1_CHECK
    L1_CHECK -->|Found| L1_HIT
    L1_CHECK -->|Missing| L2_CHECK
    L2_CHECK -->|Found| L2_HIT
    L2_CHECK -->|Missing| L3_CALL
    L3_CALL --> L3_RESULT

    L1_HIT --> RETURN["🎯 Return Response"]
    L2_HIT --> RETURN
    L3_RESULT --> RETURN

    class L1 hotPath
    class L2 warmPath
    class L3 coldPath
    class RETURN success
```

**Not a Redis replacement.** SwiftCache handles the hot path with zero-allocation reads; Redis handles persistence and complex data structures. Together they form a two-tier caching architecture optimized for the LLM era.

---

## 🚀 Quick Start

```bash
git clone https://github.com/HongdiHe/swiftcache.git
cd swiftcache/day7-proto-buf

# Start 3-node cluster
go run main.go -port=8001 &
go run main.go -port=8002 &
go run main.go -port=8003 -api=1

# Query a key
curl "http://localhost:9999/api?key=Tom"
# → "630"
```

---

## 🏗 Architecture

```mermaid
flowchart TB
    classDef hotNode fill:#dcfce7,stroke:#22c55e,stroke-width:2px,color:#000
    classDef apiNode fill:#fef3c7,stroke:#f59e0b,stroke-width:2px,color:#000
    classDef hashRing fill:#f3e8ff,stroke:#a855f7,stroke-width:2px,color:#000
    classDef infraNode fill:#dbeafe,stroke:#3b82f6,stroke-width:2px,color:#000
    classDef client fill:#dcfce7,stroke:#22c55e,stroke-width:2px,color:#000

    CLIENT["👤 Client<br/>HTTP GET"]

    subgraph API ["🌐 HTTP API Layer"]
        API_ENDPOINT["GET /api?key="]
    end

    subgraph CLUSTER ["⚙️ Cluster with Consistent Hashing"]
        direction TB

        HASH_RING["🔵 Consistent Hash Ring<br/>(Virtual Nodes)"]

        subgraph NODES ["💾 Data Nodes"]
            NODE1["Node 1<br/>LRU + TTL<br/>7ns reads"]
            NODE2["Node 2<br/>LRU + TTL<br/>7ns reads"]
            NODE3["Node 3<br/>LRU + TTL<br/>7ns reads"]
        end

        HASH_RING ---|hashes to| NODE1
        HASH_RING ---|hashes to| NODE2
        HASH_RING ---|hashes to| NODE3
    end

    subgraph FEATURES ["🛡️ Reliability Features"]
        SF["🔐 SingleFlight<br/>Prevents cache stampede"]
        PB["📦 Protobuf v3<br/>Inter-node RPC<br/>3x smaller than JSON"]
    end

    CLIENT --> API_ENDPOINT
    API_ENDPOINT --> HASH_RING
    SF -.monitors.-> CLUSTER
    PB -.serializes.-> CLUSTER

    class CLIENT client
    class API_ENDPOINT apiNode
    class NODE1 hotNode
    class NODE2 hotNode
    class NODE3 hotNode
    class HASH_RING hashRing
    class SF infraNode
    class PB infraNode
```

### Key Design Decisions

| Decision | Rationale |
|----------|-----------|
| **LRU eviction** | Predictable memory usage; most-recently-used items stay hot |
| **Consistent hashing with virtual nodes** | Minimal data migration when adding/removing nodes; uniform distribution |
| **SingleFlight** | Same key requested N times concurrently → only 1 backend fetch, N responses |
| **Protobuf over JSON** | ~3× smaller payloads; ~2-3× faster deserialization for inter-node RPC |
| **No persistence** | By design. SwiftCache is ephemeral; Redis handles durability |
| **HTTP + Protobuf hybrid** | Language-agnostic HTTP API for clients; binary Protobuf for peer-to-peer communication |

---

## 📚 7-Day Progressive Build

SwiftCache was built incrementally as an **educational project**, each day tackling one core distributed caching concept:

```mermaid
timeline
    title 7-Day Progressive Build of SwiftCache

    Day 1 : 🏗️ LRU Core
         : Doubly-linked list + hashmap
         : O(1) get/put operations
         : Foundation: memory-efficient eviction

    Day 2 : 🔄 Cache Groups
         : Namespace isolation
         : Callback-based data loading
         : Separation of concerns

    Day 3 : 🌐 HTTP Server
         : REST API for language-agnostic access
         : Network: bring caching to any client

    Day 4 : 🎯 Consistent Hashing
         : Virtual nodes, minimal redistribution
         : Distribution: scale to multiple nodes

    Day 5 : 🌍 Multi-Node Cluster
         : Distributed peer-to-peer routing
         : Coordination: transparent sharding

    Day 6 : 🔐 SingleFlight
         : Deduplicate concurrent requests
         : Reliability: prevent cache stampede

    Day 7 : 📦 Protobuf Serialization
         : Binary inter-node communication
         : Performance: reduce RPC overhead
```

| Day | Topic | What's Added | Key Insight |
|-----|-------|------------|------------|
| **1** | **LRU Core** | Doubly-linked list + hashmap, O(1) get/put | Foundation: memory-efficient eviction |
| **2** | **Cache Groups** | Namespace isolation, callback-based data loading | Separation of concerns: data source abstraction |
| **3** | **HTTP Server** | REST API for language-agnostic access | Network: bring caching to any client |
| **4** | **Consistent Hashing** | Virtual nodes, minimal redistribution | Distribution: scale to multiple nodes |
| **5** | **Multi-Node Cluster** | Distributed peer-to-peer routing | Coordination: transparent sharding |
| **6** | **SingleFlight** | Deduplicate concurrent requests for same key | Reliability: prevent cache stampede |
| **7** | **Protobuf Serialization** | Binary inter-node communication | Performance: reduce RPC overhead |

Each day's code is in its own directory (`day1-lru/`, `day2-single-node/`, ..., `day7-proto-buf/`) — a valuable learning resource for understanding distributed caching design patterns.

---

## 📊 Benchmarks

### Core LRU (Go benchmark)

| Operation | Latency | Allocations |
|-----------|---------|-------------|
| **Get** | **7.08 ns/op** | **0 allocs/op** |
| **Add** | **12.12 ns/op** | **0 allocs/op** |
| **Get (miss)** | **10.88 ns/op** | **0 allocs/op** |
| **Add (with eviction)** | **109.8 ns/op** | **3 allocs/op** |

**Analysis:** Reads are near-instantaneous with zero memory allocations. Evictions incur expected allocations due to element removal.

### HTTP Service Performance (wrk load test)

| Concurrency | QPS | Avg Latency | P99 Latency | Success Rate |
|-------------|-----|-------------|------------|--------------|
| 10 | 8,174 | 1.12ms | ~10ms | 100% |
| 50 | 4,290 | 11.5ms | ~50ms | 100% |
| **100** | **4,687** | **20.68ms** | **~100ms** | **100%** |

**Key takeaways:**
- Low-concurrency scenario (10): excellent 8K+ QPS
- Medium-concurrency scenario (50): 4K+ QPS with reasonable latency
- High-concurrency scenario (100): stable performance, 100% reliability
- Zero request failures across all tests

### Concurrent Workload (Mixed)

- **Mixed workload**: 1844 ns/op, 7 B/op, 0 allocs/op
- **SingleFlight effectiveness**: Multiple concurrent requests for same key share one backend fetch

> **Educational project benchmarks.** For production caching at massive scale, see Redis (50-100K QPS) or Memcached (80-200K QPS).

---

## 🔗 EduAgent Integration

SwiftCache serves as the **L1 cache layer** in [EduAgent](https://github.com/HongdiHe/edu-agent)'s AI response pipeline:

```mermaid
flowchart TD
    classDef cache fill:#dcfce7,stroke:#22c55e,stroke-width:2px
    classDef llm fill:#fee2e2,stroke:#ef4444,stroke-width:2px
    classDef success fill:#d1fae5,stroke:#10b981,stroke-width:2px

    USER["👤 User Request"]
    FP["🔍 Content Fingerprint<br/>CrossHash"]
    SC["⚡ SwiftCache<br/>L1 Cache"]

    SC -->|HIT<br/>60-80% rate| RETURN1["✅ Return<br/>Immediately"]
    SC -->|MISS| LLM["🤖 Run LLM<br/>Pipeline"]
    LLM --> PUT["💾 SwiftCache PUT<br/>TTL=1h"]
    PUT --> RETURN2["✅ Return<br/>Result"]

    CB["🔌 Circuit Breaker<br/>aiobreaker"]

    USER --> FP
    FP --> SC
    CB -.monitors.-> SC

    class SC cache
    class LLM llm
    class RETURN1 success
    class RETURN2 success
```

**Impact:** With a measured 60-80% cache hit rate on repeated educational content, SwiftCache eliminates the majority of expensive LLM API calls, reducing both latency and cost.

**Resilience:** A circuit breaker (aiobreaker) in EduAgent handles SwiftCache failures gracefully:
- 5 consecutive failures → open breaker
- Pipeline degrades to no-cache mode
- Automatic recovery attempted after 30 seconds

---

## 🇨🇳 中文说明

### 项目简介

SwiftCache 是一个用 Go 实现的**分布式 LRU 缓存系统**，定位为轻量级 L1 热路径缓存，与 Redis（L2）互补。不做持久化，专注于短生命周期数据（如 LLM 响应）的极速缓存。

### 核心特性

- **极速读取**：LRU Get 7ns/op，零内存分配
- **一致性哈希**：虚拟节点均衡分布，节点增减最小化数据迁移
- **SingleFlight**：同一 key 并发请求只触发一次回源，防缓存击穿
- **Protobuf**：二进制序列化优化节点间通信，比 JSON 快 3 倍
- **HTTP API**：语言无关，任何服务均可调用
- **分布式集群**：支持多节点部署，一致哈希自动分片

### 七天渐进式构建

从 Day1 的 LRU 核心到 Day7 的 Protobuf 序列化，每天解决一个分布式缓存核心问题。每天的代码在独立目录中，既是完整功能版本，也是宝贵的学习资源。

**推荐学习路径：**
1. Day1-2: 理解 LRU 和单机缓存基础
2. Day3-4: 理解分布式系统的网络层和数据分片
3. Day5-6: 深入理解高并发和故障恢复
4. Day7: 性能优化和实战考量

### 在 EduAgent 中的角色

作为 [EduAgent](https://github.com/HongdiHe/edu-agent) AI 流水线的 L1 缓存层，实测命中率 60-80%。EduAgent 端集成了断路器（aiobreaker），SwiftCache 故障时自动降级为无缓存模式，30 秒后尝试恢复。

### 性能指标

| 指标 | 数值 | 说明 |
|-----|------|------|
| Get 延迟 | 7 ns | 纳秒级，近内存访问速度 |
| 内存分配 | 0 alloc | 零分配，GC 无压力 |
| 低并发 QPS | 8,174 | 10 并发，100% 成功率 |
| 高并发 QPS | 4,687 | 100 并发，100% 成功率 |
| Protobuf 优势 | 3× 更小 | 相比 JSON 序列化 |

---

## License

MIT — see [LICENSE](LICENSE)
