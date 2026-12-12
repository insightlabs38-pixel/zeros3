//go:build linux

package main

import (
	"bytes"
	"fmt"
	"io"
	"compress/gzip"
 "os"
 "path/filepath"
 "slices"
	"net/http"
	"net/http/httptest"
 "net/http/httputil"
 "net/url"
 "sync/atomic"
	"testing"
	"time"
)

func TestMA2210SignedBundleReadGrouping(t *testing.T) {
	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
	g1CDCSpecific(t,"layout")
 for _,cohort:=range []string{"nginx","zstd"}{t.Run(cohort,func(t *testing.T){
	r := newDF22Remote(t)
	oldAdaptive := remoteAdaptive
	remoteAdaptive = false
	defer func() { remoteAdaptive = oldAdaptive; ma2208Mode.Store(0) }()
	dir := t.TempDir()
	st, e := OpenStore(dir)
	mustOK(t, e)
	mustOK(t, st.CreateBucket("b"))
	var raw []byte
  root:=os.Getenv("LR631_CORPUS")
  paths,e:=filepath.Glob(filepath.Join(root,cohort+"-*.tar.gz"));mustOK(t,e)
  slices.Sort(paths)
  if len(paths)<4{t.Fatal("missing pinned release histories",paths)}
  for _,p:=range paths{
   f,e:=os.Open(p);mustOK(t,e)
   zr,e:=gzip.NewReader(f);mustOK(t,e)
   raw,e=io.ReadAll(zr);mustOK(t,e);mustOK(t,zr.Close());mustOK(t,f.Close())
   _,e=st.PutObject("b","k",raw,"application/x-tar",nil);mustOK(t,e)
  }
  mustOK(t, st.Close())
	_, e = tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
	mustOK(t, e)
	target,e:=url.Parse(r.url);mustOK(t,e)
 proxy:=httputil.NewSingleHostReverseProxy(target)
 var delay atomic.Int64
 bridge:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,req *http.Request){
  if req.Method==http.MethodGet && delay.Load()!=0{time.Sleep(time.Duration(delay.Load()))}
  proxy.ServeHTTP(w,req)
 }))
 defer bridge.Close()
 mustOK(t,RemoteInit(dir,remoteConfig{Endpoint:bridge.URL,Bucket:r.bucket,Region:"us-east-1"}))
 st,e=OpenStore(dir);mustOK(t,e)
 opt:=DefaultRemoteOffloadOptions()
 opt.Apply=true;opt.BundleBelow=24<<20;opt.BundleTarget=28<<20
 _,e=st.remoteOffload(opt);mustOK(t,e)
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
	if many<2{t.Logf("no bundled stubs, retained workload as an unbundled control")}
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
	t.Logf("MA2210 geometry origins=%d widest_bundle=%d", len(counts), many)
	var joins int64
	for _,ms:=range []int{0,8}{
 delay.Store(int64(time.Duration(ms)*time.Millisecond))
 for _, lane := range []string{"whole", "wide", "short"} {
		for rep := range 5 {
			for arm := range 2 {
				mode := 3*((rep + arm) % 2)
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
					req(len(raw)/8,len(raw)/2)
				default:
					req(len(raw)/3,len(raw)/3+4096)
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
				t.Logf("MA2210 row delay_ms=%d lane=%s rep=%d mode=%d signed=1 joined=%d origin_gets=%d origin_bytes=%d wall=%d", ms, lane, rep, mode, j, d.Gets, d.GetBytes, wall.Nanoseconds())
			}
		}
	}
	}
 if joins == 0 {
		t.Log("no cross-stub joins in timed request shapes")
	}
})}
}
