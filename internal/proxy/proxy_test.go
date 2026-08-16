package proxy

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/kkye69/relayhub/internal/stats"
)

func TestProxyForwardsAndCounts(t *testing.T) {
	// 假上游
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "hello from upstream")
	}))
	defer up.Close()

	st := stats.New()
	mux := Mux([]Backend{{Name: "api", Upstream: up.URL, PathPrefix: "/"}}, st)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	// 走代理
	resp, err := http.Get(srv.URL + "/anything")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if string(body) != "hello from upstream" {
		t.Fatalf("代理没正确转发，实际 %q", string(body))
	}

	// 统计应记录这次
	snap := st.Snapshot()
	if len(snap) != 1 {
		t.Fatalf("应有 1 个上游统计，实际 %d", len(snap))
	}
	if snap[0].Requests != 1 {
		t.Fatalf("请求数应为 1，实际 %d", snap[0].Requests)
	}
	if snap[0].BytesOut != int64(len("hello from upstream")) {
		t.Fatalf("出字节数不对，实际 %d", snap[0].BytesOut)
	}

	// /__stats 接口
	rs, err := http.Get(srv.URL + "/__stats")
	if err != nil {
		t.Fatal(err)
	}
	defer rs.Body.Close()
	var out map[string]any
	if err := json.NewDecoder(rs.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if _, ok := out["backends"]; !ok {
		t.Fatal("/__stats 没返回 backends")
	}
}

func TestProxyBadGateway(t *testing.T) {
	st := stats.New()
	// 指一个不存在的上游
	mux := Mux([]Backend{{Name: "dead", Upstream: "http://127.0.0.1:1", PathPrefix: "/"}}, st)
	srv := httptest.NewServer(mux)
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadGateway {
		t.Fatalf("上游挂了应返回 502，实际 %d", resp.StatusCode)
	}
	if st.Snapshot()[0].Errors != 1 {
		t.Fatal("错误应该被记下来")
	}
}
