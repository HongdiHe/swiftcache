package geecache

import (
	"fmt"
	"log"
	"reflect"
	"testing"
)

var db = map[string]string{
	"Tom":  "630",
	"Jack": "589",
	"Sam":  "567",
}

func TestGetter(t *testing.T) {
	var f Getter = GetterFunc(func(key string) ([]byte, error) {
		return []byte(key), nil
	})

	expect := []byte("key")
	if v, _ := f.Get("key"); !reflect.DeepEqual(v, expect) {
		t.Fatal("callback failed")
	}
}

func TestGet(t *testing.T) {
	loadCounts := make(map[string]int, len(db))
	gee := NewGroup("scores", 2<<10, GetterFunc(
		func(key string) ([]byte, error) {
			log.Printf("[SlowDB] search key: %s\n", key)
			if v, ok := db[key]; ok {
				if _, ok := loadCounts[key]; !ok {
					loadCounts[key] = 0
				}
				loadCounts[key]++
				return []byte(v), nil
			}
			return nil, fmt.Errorf("%s not exist", key)
		}))

	for k, v := range db {
		if view, err := gee.Get(k); err != nil || view.String() != v {
			t.Fatal("failed to get value of Tom")
		}
		if _, err := gee.Get(k); err != nil || loadCounts[k] > 1 {
			t.Fatalf("cache %s miss", k)
		}
	}

	if view, err := gee.Get("unknown"); err == nil {
		t.Fatalf("the value of unknow should be empty, but %s got", view)
	}
}

func TestGetGroup(t *testing.T) {
	groupName := "scores"
	NewGroup(groupName, 2<<10, GetterFunc(
		func(key string) (bytes []byte, err error) { return }))
	if group := GetGroup(groupName); group == nil || group.name != groupName {
		t.Fatalf("group %s not exist", groupName)
	}

	if group := GetGroup(groupName + "111"); group != nil {
		t.Fatalf("expect nil, but %s got", group.name)
	}
}

// Benchmark tests for cache Group performance

func BenchmarkGetCacheHit(b *testing.B) {
	gee := NewGroup("bench_scores", 2<<10, GetterFunc(
		func(key string) ([]byte, error) {
			if v, ok := db[key]; ok {
				return []byte(v), nil
			}
			return nil, fmt.Errorf("%s not exist", key)
		}))

	// Warm up cache
	gee.Get("Tom")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		gee.Get("Tom")
	}
}

func BenchmarkGetCacheMiss(b *testing.B) {
	callCount := 0
	gee := NewGroup("bench_miss", 2<<10, GetterFunc(
		func(key string) ([]byte, error) {
			callCount++
			if v, ok := db[key]; ok {
				return []byte(v), nil
			}
			return nil, fmt.Errorf("%s not exist", key)
		}))

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := fmt.Sprintf("key_%d", i)
		gee.Get(key)
	}
}

func BenchmarkGetMixedWorkload(b *testing.B) {
	gee := NewGroup("bench_mixed", 2<<10, GetterFunc(
		func(key string) ([]byte, error) {
			if v, ok := db[key]; ok {
				return []byte(v), nil
			}
			return []byte("default"), nil
		}))

	// Warm up cache with some keys
	gee.Get("Tom")
	gee.Get("Jack")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// 70% cache hit, 30% cache miss
		if i%10 < 7 {
			gee.Get("Tom")
		} else {
			key := fmt.Sprintf("key_%d", i)
			gee.Get(key)
		}
	}
}
