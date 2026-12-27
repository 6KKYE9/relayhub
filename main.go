package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/kkye69/relayhub/internal/proxy"
	"github.com/kkye69/relayhub/internal/stats"
)

func main() {
	addr := flag.String("addr", ":8080", "代理监听地址")
	api := flag.String("api", "http://127.0.0.1:9000", "默认上游地址")
	flag.Parse()

	st := stats.New()
	backends := []proxy.Backend{
		{Name: "api", Upstream: *api, PathPrefix: "/"},
	}
	mux := proxy.Mux(backends, st)
	fmt.Printf("relayhub 监听 %s，转发到 %s\n", *addr, *api)
	fmt.Println("流量统计: GET /__stats")
	srv := &http.Server{Addr: *addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
