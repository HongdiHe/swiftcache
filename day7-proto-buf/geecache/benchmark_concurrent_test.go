package geecache

import (
	"fmt"
	"sync"
	"testing"
)

// Benchmark concurrent Get operations

func BenchmarkConcurrentGetCacheHit(b *testing.B) {
	gee := NewGroup("concurrent_hit", 2<<10, GetterFunc(
		func(key string) ([]byte, error) {
			return []byte("value"), nil
		}))

	// Warm up cache
	gee.Get("key")

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			gee.Get("key")
		}
	})
}

func BenchmarkConcurrentGetCacheMiss(b *testing.B) {
	counter := 0
	var mu sync.Mutex
	gee := NewGroup("concurrent_miss", 2<<10, GetterFunc(
		func(key string) ([]byte, error) {
			mu.Lock()
			counter++
			mu.Unlock()
			return []byte("value"), nil
		}))

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			key := fmt.Sprintf("key_%d", i)
			gee.Get(key)
			i++
		}
	})
}

func BenchmarkConcurrentGetSameKey(b *testing.B) {
	callCount := 0
	var mu sync.Mutex
	gee := NewGroup("concurrent_same", 2<<10, GetterFunc(
		func(key string) ([]byte, error) {
			mu.Lock()
			callCount++
			mu.Unlock()
			return []byte("value"), nil
		}))

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			// All goroutines request the same key
			// SingleFlight should ensure only one load happens
			gee.Get("same_key")
		}
	})
}

func BenchmarkConcurrentGetMultipleKeys(b *testing.B) {
	gee := NewGroup("concurrent_multi", 2<<20, GetterFunc(
		func(key string) ([]byte, error) {
			return []byte("value_" + key), nil
		}))

	// Pre-populate with some keys
	for i := 0; i < 100; i++ {
		gee.Get(fmt.Sprintf("key_%d", i))
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			// Mix of cache hits and misses
			key := fmt.Sprintf("key_%d", i%150)
			gee.Get(key)
			i++
		}
	})
}

func BenchmarkConcurrentGetMixedWorkload(b *testing.B) {
	gee := NewGroup("concurrent_mixed", 2<<15, GetterFunc(
		func(key string) ([]byte, error) {
			return []byte("value_" + key), nil
		}))

	// Warm up with popular keys
	popularKeys := []string{"user:1", "user:2", "user:3"}
	for _, key := range popularKeys {
		gee.Get(key)
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			var key string
			// 80% popular keys (cache hit), 20% unique keys (cache miss)
			if i%10 < 8 {
				key = popularKeys[i%len(popularKeys)]
			} else {
				key = fmt.Sprintf("unique:%d", i)
			}
			gee.Get(key)
			i++
		}
	})
}
