package main

/*
Peer cache server (original behaviour, unchanged):
  $ curl "http://localhost:9999/api?key=Tom"
  630

REST API for external clients (e.g. EduAgent):
  # store a value with 1-hour TTL
  $ curl -X PUT "http://localhost:9001/api/cache/questions/abc123?ttl=3600" -d '{"rewrites":["..."]}'

  # fetch it
  $ curl "http://localhost:9001/api/cache/questions/abc123"

  # cache hit-rate stats
  $ curl "http://localhost:9001/api/stats"
*/

import (
	"flag"
	"fmt"
	"geecache"
	"log"
	"net/http"
)

var db = map[string]string{
	"Tom":  "630",
	"Jack": "589",
	"Sam":  "567",
}

func createGroup() *geecache.Group {
	return geecache.NewGroup("scores", 2<<10, geecache.GetterFunc(
		func(key string) ([]byte, error) {
			log.Printf("[SlowDB] search key: %s\n", key)
			if v, ok := db[key]; ok {
				return []byte(v), nil
			}
			return nil, fmt.Errorf("%s not exist", key)
		}))
}

func startCacheServer(addr string, addrs []string, gee *geecache.Group) {
	peers := geecache.NewHTTPPool(addr)
	peers.Set(addrs...)
	gee.RegisterPeers(peers)
	log.Println("geecache peer server running at", addr)
	log.Fatal(http.ListenAndServe(addr[7:], peers))
}

func startAPIServer(apiAddr string, gee *geecache.Group) {
	http.Handle("/api", http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			key := r.URL.Query().Get("key")
			view, err := gee.Get(key)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Write(view.ByteSlice())
		}))
	log.Println("frontend API server running at", apiAddr)
	log.Fatal(http.ListenAndServe(apiAddr[7:], nil))
}

func main() {
	var port    int
	var api     bool
	var restPort int
	flag.IntVar(&port,     "port",      8001,  "GeeCache peer server port")
	flag.BoolVar(&api,     "api",       false, "Start legacy /api server?")
	flag.IntVar(&restPort, "rest-port", 9001,  "REST API server port (for EduAgent)")
	flag.Parse()

	apiAddr := "http://localhost:9999"
	addrMap := map[int]string{
		8001: "http://localhost:8001",
		8002: "http://localhost:8002",
		8003: "http://localhost:8003",
	}

	var addrs []string
	for _, v := range addrMap {
		addrs = append(addrs, v)
	}

	gee := createGroup()

	if api {
		go startAPIServer(apiAddr, gee)
	}

	// ── REST API for external clients ──────────────────────────────────────
	restAddr := fmt.Sprintf(":%d", restPort)
	rest := geecache.NewRestServer(restAddr)
	rest.Start()

	startCacheServer(addrMap[port], addrs, gee)
}
