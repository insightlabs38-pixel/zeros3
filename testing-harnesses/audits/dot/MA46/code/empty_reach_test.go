package main

import (
	"testing"
	"time"
)

func TestMA46EmptyContext(t *testing.T) {
	s := &Store{root: t.TempDir()}
	s.auth.mayChecked.Store(time.Now().UnixNano())
	var out reachabilityResult
	c := s.newAuthReachCtx(&out)
	c.finish()
	if out.authPresent || out.AuthFiles != 0 || len(out.AuthLive) != 0 || len(out.AuthOrphans) != 0 {
		t.Fatal("empty store classified as authority")
	}
}
func BenchmarkMA46EmptyContext(b *testing.B) {
	s := &Store{root: b.TempDir()}
	s.auth.mayChecked.Store(time.Now().UnixNano())
	b.ReportAllocs()
	for b.Loop() {
		var out reachabilityResult
		c := s.newAuthReachCtx(&out)
		c.finish()
		ma46BenchSink = out.AuthFiles
	}
}
