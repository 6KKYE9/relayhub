package stats

import (
	"sync"
	"sync/atomic"
	"time"
)

// Counter 记录单个上游的流量统计。
type Counter struct {
	Name      string
	Requests  int64
	BytesIn   int64 // 代理收到的请求体字节（向上游发的）
	BytesOut  int64 // 代理回给客户端的响应体字节
	Errors    int64
	StartedAt time.Time
}

// Snapshot 是某一刻的只读拷贝。
type Snapshot struct {
	Name      string
	Requests  int64
	BytesIn   int64
	BytesOut  int64
	Errors    int64
	UptimeSec int64
}

// Stats 管理多个上游的计数。
type Stats struct {
	mu       sync.RWMutex
	counters map[string]*Counter
}

// New 新建统计中心。
func New() *Stats {
	return &Stats{counters: make(map[string]*Counter)}
}

func (s *Stats) get(name string) *Counter {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.counters[name]
	if !ok {
		c = &Counter{Name: name, StartedAt: time.Now()}
		s.counters[name] = c
	}
	return c
}

// RecordRequest 记一次请求（成功与否都算）。
func (s *Stats) RecordRequest(name string, bytesIn, bytesOut int64, err bool) {
	c := s.get(name)
	atomic.AddInt64(&c.Requests, 1)
	atomic.AddInt64(&c.BytesIn, bytesIn)
	atomic.AddInt64(&c.BytesOut, bytesOut)
	if err {
		atomic.AddInt64(&c.Errors, 1)
	}
}

// Snapshot 返回所有上游的当前快照（副本）。
func (s *Stats) Snapshot() []Snapshot {
	s.mu.RLock()
	names := make([]string, 0, len(s.counters))
	for n := range s.counters {
		names = append(names, n)
	}
	s.mu.RUnlock()

	out := make([]Snapshot, 0, len(names))
	for _, n := range names {
		c := s.get(n)
		out = append(out, Snapshot{
			Name:      c.Name,
			Requests:  atomic.LoadInt64(&c.Requests),
			BytesIn:   atomic.LoadInt64(&c.BytesIn),
			BytesOut:  atomic.LoadInt64(&c.BytesOut),
			Errors:    atomic.LoadInt64(&c.Errors),
			UptimeSec: int64(time.Since(c.StartedAt).Seconds()),
		})
	}
	return out
}
