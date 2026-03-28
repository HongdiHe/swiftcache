package geecache

// rest_api.go — Simple REST cache API for external clients (e.g. EduAgent).
//
// Routes:
//   GET    /api/cache/{group}/{key}          → fetch value (JSON)
//   PUT    /api/cache/{group}/{key}?ttl=300  → store value (body = raw string)
//   DELETE /api/cache/{group}/{key}          → evict key
//   GET    /api/stats                        → hit/miss counters per group
//
// This is intentionally separate from the peer protocol (/_geecache/…),
// which uses Protobuf and is for inter-node communication only.

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"geecache/lru"
)

// ── In-process write store (GET still goes through Group.Get → loader/peer) ──

type stringValue string

func (s stringValue) Len() int { return len(s) }

type restStore struct {
	mu    sync.RWMutex
	cache *lru.CacheTTL
}

func newRestStore(maxMB int64) *restStore {
	return &restStore{cache: lru.NewTTL(maxMB*1024*1024, nil)}
}

func (s *restStore) set(key, val string, ttl time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cache.AddWithTTL(key, stringValue(val), ttl)
}

func (s *restStore) get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.cache.Get(key)
	if !ok {
		return "", false
	}
	return string(v.(stringValue)), true
}

func (s *restStore) del(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cache.Delete(key)
}

func (s *restStore) stats() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return map[string]interface{}{
		"entries":  s.cache.Len(),
		"hits":     s.cache.Hits,
		"misses":   s.cache.Misses,
		"hit_rate": fmt.Sprintf("%.2f%%", s.cache.HitRate()*100),
	}
}

// ── REST server ───────────────────────────────────────────────────────────────

// RestServer exposes a JSON REST API on top of SwiftCache.
type RestServer struct {
	store *restStore
	addr  string
}

// NewRestServer creates a REST server backed by a 256 MB in-process store.
func NewRestServer(addr string) *RestServer {
	return &RestServer{
		store: newRestStore(256),
		addr:  addr,
	}
}

// Start begins listening. Non-blocking — launches a goroutine.
func (rs *RestServer) Start() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/cache/", rs.handleCache)
	mux.HandleFunc("/api/stats", rs.handleStats)

	log.Printf("[SwiftCache REST] listening on %s", rs.addr)
	go func() {
		if err := http.ListenAndServe(rs.addr, mux); err != nil {
			log.Fatalf("[SwiftCache REST] %v", err)
		}
	}()
}

// handleCache dispatches GET / PUT / DELETE for /api/cache/{group}/{key}
func (rs *RestServer) handleCache(w http.ResponseWriter, r *http.Request) {
	// Extract {group}/{key} from path
	path := strings.TrimPrefix(r.URL.Path, "/api/cache/")
	parts := strings.SplitN(path, "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		http.Error(w, `{"error":"path must be /api/cache/{group}/{key}"}`, http.StatusBadRequest)
		return
	}
	group, key := parts[0], parts[1]
	storeKey := group + ":" + key

	switch r.Method {

	case http.MethodGet:
		val, ok := rs.store.get(storeKey)
		if !ok {
			http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"key": key, "value": val})

	case http.MethodPut:
		body, err := io.ReadAll(r.Body)
		if err != nil || len(body) == 0 {
			http.Error(w, `{"error":"empty body"}`, http.StatusBadRequest)
			return
		}
		ttlSec, _ := strconv.Atoi(r.URL.Query().Get("ttl"))
		ttl := time.Duration(ttlSec) * time.Second // 0 = no expiry

		rs.store.set(storeKey, string(body), ttl)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"key": key, "ttl_sec": ttlSec, "stored": true,
		})

	case http.MethodDelete:
		rs.store.del(storeKey)
		w.WriteHeader(http.StatusNoContent)

	default:
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
	}
}

func (rs *RestServer) handleStats(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(rs.store.stats())
}
