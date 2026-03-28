# 压测快速开始 🚀

## 一键运行

```bash
# 1. 启动服务（需要 3 个终端）
cd day7-proto-buf
go run main.go -port=8001 &
go run main.go -port=8002 &
go run main.go -port=8003 -api=1 &

# 2. 运行压测（新终端）
cd benchmark
./run_benchmark.sh quick
```

## 常用命令

```bash
# 单元测试
cd ../geecache
go test -bench=. -benchmem ./lru/                    # LRU 性能测试
go test -bench=BenchmarkGet -benchmem                # Group 性能测试
go test -bench=BenchmarkConcurrent -benchmem         # 并发性能测试

# HTTP 压测
cd ../benchmark
go run http_benchmark.go -c=10 -n=1000               # 基础压测
go run http_benchmark.go -c=100 -n=10000             # 高并发压测
go run http_benchmark.go -c=50 -d=60                 # 持续 60 秒压测

# 使用脚本
./run_benchmark.sh                                   # 交互式菜单
./run_benchmark.sh quick                             # 快速压测
./run_benchmark.sh stress                            # 压力测试
./run_benchmark.sh all                               # 完整测试套件
```

## 参数说明

| 参数 | 说明 | 默认值 |
|------|------|--------|
| `-url` | 测试 URL | http://localhost:9999/api?key=Tom |
| `-c` | 并发数 | 10 |
| `-n` | 总请求数 | 1000 |
| `-d` | 测试时长（秒） | 0 (使用 -n) |

## 性能指标解读

```
BenchmarkAdd-8    5000000    250 ns/op    128 B/op    2 allocs/op
              ↑         ↑          ↑          ↑            ↑
           CPU核数   执行次数   每次耗时   内存分配   分配次数
```

更快 = 更低的 ns/op、更少的 B/op、更少的 allocs/op

## 完整文档

查看详细文档：[README.md](README.md) 和 [../../BENCHMARK_GUIDE.md](../../BENCHMARK_GUIDE.md)
