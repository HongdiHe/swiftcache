# GeeCache 压测工具

这个目录包含了用于测试 GeeCache 性能的各种压测工具和脚本。

## 目录结构

```
benchmark/
├── http_benchmark.go      # HTTP 服务压测程序
├── run_benchmark.sh       # 自动化压测脚本
└── README.md             # 本文档
```

## 快速开始

### 1. 启动 GeeCache 服务

首先需要启动 GeeCache 的多节点服务。打开 3-4 个终端窗口：

```bash
# 终端 1 - 启动节点 1
cd ../
go run main.go -port=8001

# 终端 2 - 启动节点 2
go run main.go -port=8002

# 终端 3 - 启动节点 3 和 API 服务器
go run main.go -port=8003 -api=1
```

等待所有服务启动完成。

### 2. 运行压测

#### 方式一：使用自动化脚本（推荐）

```bash
cd benchmark
chmod +x run_benchmark.sh
./run_benchmark.sh
```

这将启动交互式菜单，你可以选择：
1. 快速压测（默认设置）
2. 单元基准测试（LRU、Group、并发）
3. 并发级别测试（1, 10, 50, 100, 200）
4. 压力测试（10000 请求）
5. 自定义压测
6. 运行所有测试

#### 方式二：使用命令行参数

```bash
# 快速压测
./run_benchmark.sh quick

# 单元测试
./run_benchmark.sh unit

# 并发测试
./run_benchmark.sh concurrency

# 压力测试
./run_benchmark.sh stress

# 运行所有测试
./run_benchmark.sh all
```

#### 方式三：直接使用 Go 程序

```bash
# 基本用法
go run http_benchmark.go

# 自定义参数
go run http_benchmark.go -url="http://localhost:9999/api?key=Tom" -c=50 -n=5000

# 基于时长的测试（运行 30 秒）
go run http_benchmark.go -d=30 -c=100
```

## 压测参数说明

### http_benchmark.go 参数

- `-url`: 要测试的 URL（默认：`http://localhost:9999/api?key=Tom`）
- `-c`: 并发数（默认：10）
- `-n`: 总请求数（默认：1000）
- `-d`: 测试时长（秒），设置后忽略 `-n` 参数（默认：0，使用 `-n`）

示例：
```bash
# 100 并发，发送 10000 个请求
go run http_benchmark.go -c=100 -n=10000

# 50 并发，持续运行 60 秒
go run http_benchmark.go -c=50 -d=60

# 测试不同的 key
go run http_benchmark.go -url="http://localhost:9999/api?key=Jack"
```

## 单元基准测试

在项目根目录运行：

```bash
# LRU 缓存性能测试
cd geecache/lru
go test -bench=. -benchmem

# Group Get 操作性能测试
cd geecache
go test -bench=BenchmarkGet -benchmem

# 并发场景性能测试
go test -bench=BenchmarkConcurrent -benchmem
```

### 基准测试说明

#### LRU 缓存测试
- `BenchmarkAdd`: 测试添加元素的性能
- `BenchmarkGet`: 测试获取元素的性能
- `BenchmarkAddWithEviction`: 测试带淘汰的添加性能
- `BenchmarkGetMiss`: 测试缓存未命中的性能

#### Group 操作测试
- `BenchmarkGetCacheHit`: 测试缓存命中场景
- `BenchmarkGetCacheMiss`: 测试缓存未命中场景
- `BenchmarkGetMixedWorkload`: 测试混合工作负载（70% 命中，30% 未命中）

#### 并发测试
- `BenchmarkConcurrentGetCacheHit`: 并发缓存命中测试
- `BenchmarkConcurrentGetCacheMiss`: 并发缓存未命中测试
- `BenchmarkConcurrentGetSameKey`: 测试 SingleFlight 效果
- `BenchmarkConcurrentGetMultipleKeys`: 多键并发访问测试
- `BenchmarkConcurrentGetMixedWorkload`: 并发混合负载测试（80% 热点数据）

## 压测结果示例

```
========== Benchmark Results ==========
Total requests:      1000
Successful requests: 1000
Failed requests:     0
Total duration:      523.456ms
Requests per second: 1910.23

Request latency:
  Min:     234µs
  Max:     45.2ms
  Average: 5.23ms
========================================
```

## 性能优化建议

根据压测结果，可以从以下几个方面优化：

1. **调整并发数**：观察不同并发级别下的 QPS 和延迟
2. **缓存容量**：根据命中率调整缓存大小
3. **节点数量**：增加节点可以提高整体吞吐量
4. **网络优化**：对于分布式场景，考虑网络延迟

## 压测场景建议

### 1. 缓存命中率测试
测试不同缓存大小对性能的影响：
```bash
# 修改 main.go 中的 cacheBytes
# 2<<10 = 2KB
# 2<<15 = 64KB
# 2<<20 = 2MB
```

### 2. 并发性能测试
测试系统在高并发下的表现：
```bash
for c in 10 50 100 200 500; do
    go run http_benchmark.go -c=$c -n=1000
done
```

### 3. 持久化压力测试
长时间运行测试系统稳定性：
```bash
go run http_benchmark.go -d=300 -c=100  # 运行 5 分钟
```

### 4. SingleFlight 效果测试
所有请求同一个 key，验证 SingleFlight 是否有效减少后端负载：
```bash
# 清空缓存后立即发送大量请求
go run http_benchmark.go -c=100 -n=1000 -url="http://localhost:9999/api?key=NewKey"
```

## 监控和分析

### 使用 pprof 性能分析

```bash
# 在 main.go 中添加
import _ "net/http/pprof"

# 在浏览器中访问
http://localhost:9999/debug/pprof/

# 生成 CPU profile
go test -bench=. -cpuprofile=cpu.prof
go tool pprof cpu.prof

# 生成内存 profile
go test -bench=. -memprofile=mem.prof
go tool pprof mem.prof
```

### 查看日志
观察服务器日志中的缓存命中情况：
```
[GeeCache] hit          # 缓存命中
[SlowDB] search key Tom # 缓存未命中，查询数据库
```

## 故障排除

1. **连接被拒绝**：确保所有节点都已启动
2. **性能差**：检查是否有防火墙或代理影响
3. **内存占用高**：调整缓存大小参数
4. **goroutine 泄漏**：使用 `go test -race` 检测竞态条件

## 更多资源

- [Go Benchmark 官方文档](https://golang.org/pkg/testing/#hdr-Benchmarks)
- [pprof 使用指南](https://golang.org/doc/diagnostics.html)
