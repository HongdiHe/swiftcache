# GeeCache 压测指南

本项目已经添加了完整的性能测试和压测工具，用于评估 GeeCache 的性能表现。

## 📋 压测工具概览

### 1. 单元级别 Benchmark 测试

#### LRU 缓存性能测试
位置：`day7-proto-buf/geecache/lru/lru_test.go`

测试项：
- `BenchmarkAdd` - 添加元素性能
- `BenchmarkGet` - 获取元素性能（命中）
- `BenchmarkAddWithEviction` - 带淘汰机制的添加性能
- `BenchmarkGetMiss` - 缓存未命中性能

运行方式：
```bash
cd day7-proto-buf/geecache/lru
go test -bench=. -benchmem
```

#### Group 操作性能测试
位置：`day7-proto-buf/geecache/geecache_test.go`

测试项：
- `BenchmarkGetCacheHit` - 缓存命中场景
- `BenchmarkGetCacheMiss` - 缓存未命中场景
- `BenchmarkGetMixedWorkload` - 混合负载（70% 命中率）

运行方式：
```bash
cd day7-proto-buf/geecache
go test -bench=BenchmarkGet -benchmem
```

#### 并发场景性能测试
位置：`day7-proto-buf/geecache/benchmark_concurrent_test.go`

测试项：
- `BenchmarkConcurrentGetCacheHit` - 并发缓存命中
- `BenchmarkConcurrentGetCacheMiss` - 并发缓存未命中
- `BenchmarkConcurrentGetSameKey` - 测试 SingleFlight 防缓存击穿
- `BenchmarkConcurrentGetMultipleKeys` - 多键并发访问
- `BenchmarkConcurrentGetMixedWorkload` - 80/20 热点数据访问

运行方式：
```bash
cd day7-proto-buf/geecache
go test -bench=BenchmarkConcurrent -benchmem
```

### 2. HTTP 服务压测工具

#### Go 压测程序
位置：`day7-proto-buf/benchmark/http_benchmark.go`

功能：
- 支持自定义并发数、请求数
- 支持基于时长的压测
- 统计 QPS、延迟（最小/最大/平均）
- 统计成功率

使用示例：
```bash
cd day7-proto-buf/benchmark

# 基本压测：10 并发，1000 请求
go run http_benchmark.go

# 高并发压测：100 并发，10000 请求
go run http_benchmark.go -c=100 -n=10000

# 时长压测：50 并发，持续 60 秒
go run http_benchmark.go -c=50 -d=60

# 测试不同的 key
go run http_benchmark.go -url="http://localhost:9999/api?key=Jack"
```

#### 自动化压测脚本
位置：`day7-proto-buf/benchmark/run_benchmark.sh`

功能：
- 交互式菜单
- 自动检查服务状态
- 支持多种压测场景
- 可运行完整测试套件

使用示例：
```bash
cd day7-proto-buf/benchmark

# 交互式菜单
./run_benchmark.sh

# 快速压测
./run_benchmark.sh quick

# 运行所有单元基准测试
./run_benchmark.sh unit

# 并发级别测试（1, 10, 50, 100, 200）
./run_benchmark.sh concurrency

# 压力测试（10000 请求）
./run_benchmark.sh stress

# 运行所有测试
./run_benchmark.sh all
```

## 🚀 快速开始

### 第一步：启动 GeeCache 服务

打开 3-4 个终端窗口：

```bash
# 终端 1
cd day7-proto-buf
go run main.go -port=8001

# 终端 2
go run main.go -port=8002

# 终端 3（同时启动 API 服务）
go run main.go -port=8003 -api=1
```

### 第二步：运行压测

```bash
# 新开一个终端
cd day7-proto-buf/benchmark

# 使用自动化脚本（推荐）
./run_benchmark.sh

# 或者直接运行 Go 程序
go run http_benchmark.go -c=50 -n=5000
```

## 📊 压测结果示例

### 单元 Benchmark 结果
```
BenchmarkAdd-8                   5000000    250 ns/op    128 B/op    2 allocs/op
BenchmarkGet-8                  10000000    120 ns/op      0 B/op    0 allocs/op
BenchmarkGetCacheHit-8           3000000    450 ns/op    256 B/op    5 allocs/op
BenchmarkConcurrentGetCacheHit-8 5000000    280 ns/op    128 B/op    3 allocs/op
```

解读：
- `5000000` - 执行次数
- `250 ns/op` - 每次操作耗时
- `128 B/op` - 每次操作分配内存
- `2 allocs/op` - 每次操作内存分配次数

### HTTP 压测结果
```
========== Benchmark Results ==========
Total requests:      10000
Successful requests: 10000
Failed requests:     0
Total duration:      5.234s
Requests per second: 1910.23

Request latency:
  Min:     234µs
  Max:     45.2ms
  Average: 5.23ms
========================================
```

## 🎯 推荐的压测场景

### 1. 基线性能测试
```bash
# 低并发基线
go run http_benchmark.go -c=10 -n=1000

# 中等并发
go run http_benchmark.go -c=50 -n=5000

# 高并发
go run http_benchmark.go -c=200 -n=10000
```

### 2. 缓存命中率影响测试
```bash
# 测试热点数据（高命中率）
go run http_benchmark.go -url="http://localhost:9999/api?key=Tom" -c=100 -n=10000

# 测试随机数据（低命中率）
# 需要修改 http_benchmark.go 使用随机 key
```

### 3. SingleFlight 效果验证
```bash
# 大量并发请求同一个新 key
# 观察 SlowDB 日志，应该只查询一次
go run http_benchmark.go -url="http://localhost:9999/api?key=NewUser" -c=100 -n=1000
```

### 4. 长时间稳定性测试
```bash
# 运行 10 分钟
go run http_benchmark.go -d=600 -c=50
```

### 5. 完整测试套件
```bash
# 运行所有测试（需要 5-10 分钟）
./run_benchmark.sh all
```

## 🔧 性能调优建议

根据压测结果，可以从以下方面优化：

### 1. 缓存容量调优
修改 `main.go` 中的 `cacheBytes` 参数：
```go
// 当前：2KB
geecache.NewGroup("scores", 2<<10, getter)

// 优化为 2MB
geecache.NewGroup("scores", 2<<20, getter)
```

### 2. 并发控制
- LRU 缓存不是线程安全的，需要使用 mutex
- SingleFlight 可以防止缓存击穿
- 考虑使用 sync.Map 优化并发读写

### 3. 节点数量
- 增加缓存节点可以提高整体容量
- 使用一致性哈希保证负载均衡

### 4. 网络优化
- 使用 protobuf 减少传输数据量
- 启用 HTTP/2 或使用 gRPC
- 考虑使用连接池

## 📈 性能监控

### 使用 pprof
```bash
# 在代码中添加
import _ "net/http/pprof"

# CPU profiling
go test -bench=BenchmarkConcurrent -cpuprofile=cpu.prof
go tool pprof cpu.prof

# Memory profiling
go test -bench=BenchmarkConcurrent -memprofile=mem.prof
go tool pprof mem.prof

# 生成图形化报告（需要安装 graphviz）
go tool pprof -http=:8080 cpu.prof
```

### 查看运行时指标
```bash
# 访问 pprof web 界面
http://localhost:9999/debug/pprof/

# 查看 goroutine
http://localhost:9999/debug/pprof/goroutine

# 查看堆内存
http://localhost:9999/debug/pprof/heap
```

## 🐛 故障排查

### 问题：连接被拒绝
**解决**：确保所有节点都已启动并监听正确端口

### 问题：性能突然下降
**排查**：
1. 检查缓存命中率（观察 `[GeeCache] hit` 日志）
2. 检查是否有内存泄漏（使用 pprof）
3. 检查网络延迟

### 问题：goroutine 泄漏
**解决**：
```bash
# 使用 race detector
go test -race -bench=.

# 查看 goroutine 数量
curl http://localhost:9999/debug/pprof/goroutine?debug=1
```

## 📚 参考资料

- [Go Testing 官方文档](https://golang.org/pkg/testing/)
- [Go Benchmarks 最佳实践](https://dave.cheney.net/2013/06/30/how-to-write-benchmarks-in-go)
- [详细使用说明](day7-proto-buf/benchmark/README.md)

## 🎉 总结

本项目现在具备完整的压测能力：

✅ **单元级别**：LRU、Group、并发操作基准测试
✅ **服务级别**：HTTP API 压测工具
✅ **自动化**：一键运行的压测脚本
✅ **文档齐全**：详细的使用说明和调优建议

开始你的性能测试之旅吧！
