package proxy

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/kkye69/relayhub/internal/stats"
)

// Backend 是一个上游。PathPrefix 命中才走它（最长前缀优先由调用方决定）。
type Backend struct {
	Name       string
	Upstream   string
	PathPrefix string
}

// Director 把请求转发到对应上游，并在 ModifyResponse 里统计下行字节。
// 由于 ReverseProxy 不直接暴露响应体长度，这里读一次 body 再放回，
// 对一般大小的响应没负担；超大流式响应不适合这套计数方式。
func makeProxy(b Backend, st *stats.Stats) http.Handler {
	target, _ := url.Parse(b.Upstream)
	rp := &httputil.ReverseProxy{
		Director: func(req *http.Request) {
			req.URL.Scheme = target.Scheme
			req.URL.Host = target.Host
			req.Host = target.Host
		},
		ModifyResponse: func(resp *http.Response) error {
			body, err := io.ReadAll(resp.Body)
			resp.Body.Close()
			if err != nil {
				st.RecordRequest(b.Name, 0, 0, true)
				return err
			}
			resp.Body = io.NopCloser(bytes.NewReader(body))
			st.RecordRequest(b.Name, 0, int64(len(body)), false)
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			st.RecordRequest(b.Name, 0, 0, true)
			log.Printf("[relayhub] 转发到 %s 失败: %v", b.Upstream, err)
			w.WriteHeader(http.StatusBadGateway)
			io.WriteString(w, "bad gateway")
		},
	}
	return rp
}

// Mux 按路径前缀把请求分发到对应上游，并挂一个 /__stats 查看统计。
func Mux(backends []Backend, st *stats.Stats) http.Handler {
	mux := http.NewServeMux()
	// 按 PathPrefix 长度降序，保证更具体的规则先匹配
	ordered := append([]Backend(nil), backends...)
	sortByPrefixLen(ordered)

	// 用前缀树思路：逐个注册，ServeMux 自带最长前缀匹配
	for _, b := range ordered {
		b := b
		mux.Handle(b.PathPrefix, makeProxy(b, st))
	}

	mux.HandleFunc("/__stats", func(w http.ResponseWriter, r *http.Request) {
		writeStats(w, st)
	})
	return mux
}
