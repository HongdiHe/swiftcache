package geecache

import (
	"fmt"
	"log"
	"sync"
)

// A Group is a cache namespace and associated data loaded spread over
type Group struct { //缓存组，缓存命名空间，创建多个互补干扰的独立缓存实例
	name      string //缓存组的名字
	getter    Getter //数据记载器（缓存未命中时如何获取数据）
	mainCache cache  //内部缓存实例，保证外部要访问cache,就得要通过Group访问，这样就实现了分层结构
}

// 为什么要又Group这个东西的存在呢？
// 场景：一个电商网站需要缓存多种数据
// ❌ 如果没有 Group（所有数据混在一起）
// A Getter loads data for a key.
type Getter interface { //2️⃣ 封装数据加载逻辑（Getter 回调） //问题： 缓存未命中时，如何获取数据
	Get(key string) ([]byte, error) // Getter 接口：定义数据加载方法
}

// A GetterFunc implements Getter with a function.
type GetterFunc func(key string) ([]byte, error)

// Get implements Getter interface function
func (f GetterFunc) Get(key string) ([]byte, error) {
	return f(key)
}

var (
	mu     sync.RWMutex
	groups = make(map[string]*Group)
)

// NewGroup create a new instance of Group
func NewGroup(name string, cacheBytes int64, getter Getter) (*Group, error) {
	if getter == nil {
		return nil, fmt.Errorf("nil Getter")
	}
	mu.Lock()
	defer mu.Unlock()
	g := &Group{
		name:      name,
		getter:    getter,
		mainCache: cache{cacheBytes: cacheBytes},
	}
	groups[name] = g
	return g, nil
}

// GetGroup returns the named group previously created with NewGroup, or
// nil if there's no such group.
func GetGroup(name string) *Group {
	mu.RLock()
	g := groups[name]
	mu.RUnlock()
	return g
}

// Get value for a key from cache
func (g *Group) Get(key string) (ByteView, error) { //查缓存
	if key == "" {
		return ByteView{}, fmt.Errorf("key is required")
	}

	if v, ok := g.mainCache.get(key); ok {
		log.Printf("[GeeCache] cache hit for key: %s\n", key)
		return v, nil
	}

	return g.load(key)
}

func (g *Group) load(key string) (value ByteView, err error) {
	return g.getLocally(key)
} //缓存如果没有命中，就调用load

func (g *Group) getLocally(key string) (ByteView, error) {
	bytes, err := g.getter.Get(key)
	if err != nil {
		return ByteView{}, err

	}
	value := ByteView{b: cloneBytes(bytes)}
	g.populateCache(key, value)
	return value, nil
}

func (g *Group) populateCache(key string, value ByteView) {
	g.mainCache.add(key, value)
}
