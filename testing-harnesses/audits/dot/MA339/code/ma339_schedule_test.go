package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma339Key(i int) (s [32]byte) {
	binary.LittleEndian.PutUint64(s[:8], uint64(i))
	return s
}
func ma339Memo(n int) *markMemo {
	v := &reachManifest{loaded: true, ok: true}
	m := &markMemo{m: make(map[[32]byte]*reachManifest, n), bytes: int64(n) * markMemoCost(v)}
	for i := 0; i < n; i++ {
		m.m[ma339Key(i)] = v
	}
	return m
}

func TestMA339MemoForgetExact(t *testing.T) {
	var s Store
	orig := ma339Memo(1024)
	s.markMemo.Store(orig)
	s.markMemoForget([][32]byte{ma339Key(99999), ma339Key(12345)})
	if s.markMemo.Load() != orig {
		t.Fatal("absent entries caused a new snapshot")
	}
	s.markMemoForget([][32]byte{ma339Key(30), ma339Key(30), ma339Key(555), ma339Key(12000)})
	got := s.markMemo.Load()
	if got == orig || len(got.m) != 1022 || got.bytes != 1022*markMemoCost(&reachManifest{}) {
		t.Fatal("wrong retained memo", len(got.m), got.bytes)
	}
	if len(orig.m) != 1024 || got.m[ma339Key(30)] != nil || got.m[ma339Key(555)] != nil || got.m[ma339Key(556)] == nil {
		t.Fatal("membership changed incorrectly")
	}
}

var ma339Sink *markMemo

func BenchmarkMA339Forget(b *testing.B) {
	for _, n := range []int{4096, 100000} {
		old := ma339Memo(n)
		for _, kind := range []string{"miss1", "miss64", "hit1", "hit64"} {
			sz := 1
			if kind == "miss64" || kind == "hit64" {
				sz = 64
			}
			offset := n + 100
			if kind == "hit64" || kind == "hit1" {
				offset = 16
			}
			shas := make([][32]byte, sz)
			for i := range shas {
				shas[i] = ma339Key(offset + i)
			}
			b.Run(fmt.Sprintf("%d/%s", n, kind), func(b *testing.B) {
				b.ReportAllocs()
				var s Store
				for range b.N {
					s.markMemo.Store(old)
					s.markMemoForget(shas)
					ma339Sink = s.markMemo.Load()
				}
			})
		}
	}
}

func ma339RunMark(s *Store, reuse bool) (reachabilityResult, error) {
	s.maintMu.Lock()
	defer s.maintMu.Unlock()
	ep, e := s.maintBegin()
	if e != nil {
		return reachabilityResult{}, e
	}
	defer s.maintEnd(ep)
	end, _ := s.journalEnd()
	m, p, e := s.journalRoots(ep.jOff, end, ep.jSeq)
	if e != nil {
		return reachabilityResult{}, e
	}
	opt := defaultMaintOptions()
	opt.reuse = reuse
	memo := s.markMemoFor(opt)
	result, e := s.reachabilityScanOpts(reachOpts{mark: &maintMark{ep: ep, mans: m, parts: p, jEnd: end}, memo: memo})
	s.markMemoDone(memo, &result)
	return result, e
}

func ma339Roots(r reachabilityResult) map[[32]byte]int64 {
	out := make(map[[32]byte]int64, len(r.tbl.keys))
	for i, k := range r.tbl.keys {
		out[k] = r.tbl.lens[i]
	}
	return out
}

func ma339CPU() int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return r.Stime.Nano() + r.Utime.Nano()
}
func TestMA339SignedPackedMark(t *testing.T) {
	st, e := openStoreWith(t.TempDir(), true, true, true)
	if e != nil {
		t.Fatal(e)
	}
	defer st.Close()
	if e = st.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	creds := Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}
	h := httptest.NewServer(NewServer(st, creds, "us-east-1"))
	defer h.Close()
	cfg := syncClientConfig{Endpoint: h.URL, Creds: creds, Region: "us-east-1", Bucket: "b"}
	n := 4096
	if testing.Short() {
		n = 256
	}
	for i := 0; i < n; i++ {
		body := fmt.Appendf(nil, "MA339 actual object %08d repeating alpha beta gamma", i)
		cfg.Key = fmt.Sprintf("root-%08d", i)
		resp, b, e := cfg.signAndDo(context.Background(), http.MethodPut, syncObjectPath("b", cfg.Key), body, nil)
		if e != nil || resp.StatusCode != 200 {
			t.Fatal(i, e, string(b))
		}
	}
	if len(st.packSnap().packs) == 0 {
		t.Fatal("fixture must touch actual packed manifests")
	}
	full, e := ma339RunMark(st, false)
	if e != nil || !full.OK() || len(full.ReferencedManifests) != n {
		t.Fatal(e, len(full.ReferencedManifests))
	}
	want := ma339Roots(full)
	for i := 0; i < 8; i++ {
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		c, at := ma339CPU(), time.Now()
		got, e := ma339RunMark(st, true)
		wall := time.Since(at)
		c = ma339CPU() - c
		runtime.ReadMemStats(&b)
		if e != nil || !got.OK() || got.ManifestsReused == 0 || !reflect.DeepEqual(ma339Roots(got), want) {
			t.Fatal(e, got.ManifestsReused)
		}
		fmt.Printf("MA339 %d %d %d %d %d %d\n", n, i, got.ManifestsReused, wall.Nanoseconds(), c, b.TotalAlloc-a.TotalAlloc)
	}
}
