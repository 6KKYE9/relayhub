package stats

import "testing"

func TestRecordAndSnapshot(t *testing.T) {
	s := New()
	s.RecordRequest("a", 10, 20, false)
	s.RecordRequest("a", 5, 8, true)
	snap := s.Snapshot()
	if len(snap) != 1 {
		t.Fatalf("应有 1 个上游，实际 %d", len(snap))
	}
	c := snap[0]
	if c.Requests != 2 {
		t.Fatalf("请求数应为 2，实际 %d", c.Requests)
	}
	if c.BytesIn != 15 {
		t.Fatalf("入字节应为 15，实际 %d", c.BytesIn)
	}
	if c.BytesOut != 28 {
		t.Fatalf("出字节应为 28，实际 %d", c.BytesOut)
	}
	if c.Errors != 1 {
		t.Fatalf("错误数应为 1，实际 %d", c.Errors)
	}
}

func TestMultipleBackends(t *testing.T) {
	s := New()
	s.RecordRequest("a", 1, 1, false)
	s.RecordRequest("b", 2, 2, false)
	if len(s.Snapshot()) != 2 {
		t.Fatal("应有两个上游")
	}
}
