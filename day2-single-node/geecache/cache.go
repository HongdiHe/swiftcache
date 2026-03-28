package geecache

// Day1 的 lru.Cache 没有任何并发保护！，并发安全保护 ⭐ 核心目的
import (
	"geecache/lru"
	"sync"
)

// 小写的结构体包外不可见，可封装细节，私有化，保护 lru.Cache 不被并发破坏
type cache struct { //为 geecache 包提供内部并发安全的缓存层
	mu         sync.Mutex //mu sync.Mutex 是一个互斥锁(Mutex)字段,用于保护并发访问
	lru        *lru.Cache //封装不安全的 lru.Cache
	cacheBytes int64
	//封装细节,外部通过 Group 访问而非直接访问 cache
}

func (c *cache) add(key string, value ByteView) {
	c.mu.Lock()
	defer c.mu.Unlock() //在函数结束时(无论正常返回还是 panic)自动执行解锁操作

	if c.lru == nil { //第一次使用时才创建
		c.lru = lru.New(c.cacheBytes, nil)
	}
	c.lru.Add(key, value) //在锁的保护下操作lru
}

func (c *cache) get(key string) (value ByteView, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.lru == nil {
		return
	}

	if v, ok := c.lru.Get(key); ok {
		return v.(ByteView), ok
	}

	return
}
