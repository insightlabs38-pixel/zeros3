//go:build linux

package main

import (
	"bytes"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
 "net/http/httputil"
 "net/url"
 "sync/atomic"
 "sync"
	"testing"
	"time"
)

// One finish queue shapes all GET bodies sent by this local origin proxy.
type ma2212Link struct{mu sync.Mutex; at time.Time; bps atomic.Int64}
type ma2212Writer struct{http.ResponseWriter;link *ma2212Link}
func (w ma2212Writer) Unwrap() http.ResponseWriter {return w.ResponseWriter}
func (w ma2212Writer) Write(p []byte)(int,error){
 if bps:=w.link.bps.Load();bps>0{
  wait:=time.Duration(int64(len(p))*int64(time.Second)/bps)
  w.link.mu.Lock()
  now:=time.Now()
  if w.link.at.Before(now){w.link.at=now}
  w.link.at=w.link.at.Add(wait)
  due:=w.link.at
  w.link.mu.Unlock()
  time.Sleep(time.Until(due))
 }
 return w.ResponseWriter.Write(p)
}
func TestMA2212SignedBundleReadGrouping(t *testing.T) {
	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
	g1CDCSpecific(t, "layout")
	r := newDF22Remote(t)
	oldAdaptive := remoteAdaptive
	remoteAdaptive = true
	defer func() { remoteAdaptive = oldAdaptive; ma2208Mode.Store(0) }()
	dir := t.TempDir()
	st, e := OpenStore(dir)
	mustOK(t, e)
	mustOK(t, st.CreateBucket("b"))
	raw := make([]byte, 2<<20)
	rng := rand.New(rand.NewPCG(22, 2207))
	for i := range raw {
		raw[i] = byte(rng.Uint32())
	}
	for ver := range 6 {
		if ver > 0 {
			a := ver * 251119
			z := a + (249 << 10)
			for i := a; i < z; i++ {
				raw[i] = byte(rng.Uint32())
			}
		}
		_, e = st.PutObject("b", "k", raw, "application/octet-stream", nil)
		mustOK(t, e)
	}
	mustOK(t, st.Close())
	_, e = tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
	mustOK(t, e)
	target,e:=url.Parse(r.url);mustOK(t,e)
 proxy:=httputil.NewSingleHostReverseProxy(target)
 var delay atomic.Int64
 var link ma2212Link
 bridge:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,req *http.Request){
  if req.Method==http.MethodGet && delay.Load()!=0{time.Sleep(time.Duration(delay.Load()))}
  if req.Method==http.MethodGet {proxy.ServeHTTP(ma2212Writer{w,&link},req)}else{proxy.ServeHTTP(w,req)}
 }))
 defer bridge.Close()
 st = df23Offload(t, dir, r, bridge.URL)
	defer st.Close()
	counts := map[string]int{}
	for _, p := range st.packSnap().packs {
		if b := remoteBodyAt(p.path); b != nil {
			counts[b.side.Key]++
		}
	}
	many := 0
	for _, n := range counts {
		many = max(many, n)
	}
	if many < 2 {
		t.Fatal("expected real adjacent packs in a bundled origin object", counts)
	}
	svc, signer := newTestServerAndSignerFor(t, st)
	srv := httptest.NewServer(svc)
	defer srv.Close()
	req := func(lo, hi int) {
		hdr := map[string]string{}
		want := raw
		status := http.StatusOK
		if hi > lo {
			hdr["Range"] = fmt.Sprintf("bytes=%d-%d", lo, hi-1)
			want = raw[lo:hi]
			status = http.StatusPartialContent
		}
		rsp := doSignedRequest(t, srv.Client(), srv.URL, signer, http.MethodGet, "/b/k", nil, hdr)
		got, e := io.ReadAll(rsp.Body)
		rsp.Body.Close()
		if e != nil || rsp.StatusCode != status || !bytes.Equal(got, want) {
			t.Fatal("exact signed bundled object response", e)
		}
	}
	t.Logf("MA2212 geometry origins=%d widest_bundle=%d", len(counts), many)
	var joins int64
	for _,bp:=range []int64{0,12500000}{
 ms:=8
 link.bps.Store(bp)
 delay.Store(int64(time.Duration(ms)*time.Millisecond))
 for _, lane := range []string{"whole", "wide", "short"} {
		for rep := range 5 {
			for arm := range 2 {
				mode := ((rep + arm) % 2)*3
				ma2208Mode.Store(int32(mode))
				ma2207Joins.Store(0)
				closeRemoteStore(dir)
				df23ResetCachesMem()
				rs, e := remoteStoreFor(st.root)
				mustOK(t, e)
				prior := rs.snapshot()
				started := time.Now()
				switch lane {
				case "whole":
					req(0, 0)
				case "wide":
					req(102401, 1465550)
				default:
					req(749997, 754093)
				}
				wall := time.Since(started)
				deadline := time.Now().Add(time.Second)
				for rs.ahead.Load() != 0 && time.Now().Before(deadline) {
					time.Sleep(time.Millisecond)
				}
				if rs.ahead.Load() != 0 {
					t.Fatal("prefetch did not finish")
				}
				d := remoteStatsDelta(rs.snapshot(), prior)
				if d.GetBytes == 0 {
					t.Fatal("expected real cold origin reads")
				}
				j := ma2207Joins.Load()
				joins += j
				t.Logf("MA2212 row link_Bps=%d delay_ms=%d lane=%s rep=%d mode=%d signed=1 joined=%d origin_gets=%d origin_bytes=%d wall=%d", bp, ms, lane, rep, mode, j, d.Gets, d.GetBytes, wall.Nanoseconds())
			}
		}
	}
	}
 if joins == 0 {
		t.Fatal("real manifest did not use multiple physical stubs of one bundled object")
	}
}
