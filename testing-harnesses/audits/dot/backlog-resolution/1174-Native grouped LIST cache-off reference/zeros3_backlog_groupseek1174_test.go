package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"runtime"
	"sort"
	"syscall"
	"testing"
	"time"
)

func groupCPU1174() int64 {
	var x syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &x)
	return x.Utime.Nano() + x.Stime.Nano()
}
func groupStats1174() (r [5]int64) {
	for i := range r {
		r[i] = groupSeek1174Stats[i].Swap(0)
	}
	return
}
func TestBacklogGroupSeek1174(t *testing.T) {
	t.Setenv("ZEROS3_NS_PAGE_CACHE_MIB", "0")
	widths := []int{4, 9, 12, 32, 256, 1024}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	payload := bytes.Repeat([]byte("owned namespace validation"), 64)
	put := func(k string) {
		t.Helper()
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(payload), true, ingestOptions{size: int64(len(payload))})
		if e == nil {
			_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, w := range widths {
		p := fmt.Sprintf("w%04d/", w)
		for _, g := range []string{"a", "c", "d"} {
			for i := range w {
				if g == "c" && i%2 == 1 {
					continue
				}
				put(fmt.Sprintf("%s%s/%04d", p, g, i))
			}
		}
		put(p + "leaf0")
		put(p + "leaf1")
	}
	if e = s.nsConsolidate(true); e != nil {
		t.Fatal(e)
	}
	for _, w := range widths {
		p := fmt.Sprintf("w%04d/", w)
		for i := range w {
			put(fmt.Sprintf("%sb/%04d", p, i))
			if i%2 == 1 {
				put(fmt.Sprintf("%sc/%04d", p, i))
			}
		}
		for i := 0; i < w; i += 8 {
			put(fmt.Sprintf("%sd/%04d", p, i))
		}
		for i := 1; i < w; i += 8 {
			if e = s.DeleteObject("b", fmt.Sprintf("%sd/%04d", p, i)); e != nil {
				t.Fatal(e)
			}
		}
	}
	confirm := func() {
		for _, w := range widths {
			p := fmt.Sprintf("w%04d/", w)
			x, e := s.ListObjectsV2("b", p, "", "", 100000)
			if e != nil || x.truncated || len(x.contents) != 4*w-(w+6)/8+2 {
				t.Fatal("actual flat rows", w, len(x.contents), e)
			}
			for _, k := range []string{p + "leaf0", p + "a/0000", p + "b/0000", p + "c/0000", p + "d/0000"} {
				ent, m, e := s.headServed("b", k)
				if e != nil {
					t.Fatal(e)
				}
				b, e := s.readServedRange(m, 0, ent.size)
				if e != nil || !bytes.Equal(b, payload) {
					t.Fatal("exact source payload", k, e)
				}
			}
		}
		v, e := s.Verify(true)
		if e != nil || !v.OK() {
			t.Fatal("native deep", e, v.Issues)
		}
	}
	type result struct {
		Keys, Groups []string
		Last         string
		Truncated    bool
	}
	norm := func(x listObjectsV2Page) result {
		a := result{Groups: x.commonPrefixes, Last: x.lastConsumedKey, Truncated: x.truncated}
		for _, o := range x.contents {
			a.Keys = append(a.Keys, fmt.Sprintf("%s/%s/%d", o.key, o.entry.etag, o.entry.size))
		}
		return a
	}
	for _, phase := range []string{"mixed-overlay", "consolidated-reopened"} {
		if phase == "consolidated-reopened" {
			if e = s.nsConsolidate(true); e != nil {
				t.Fatal(e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
		}
		groupSeek1174 = false
		if s.ns.gen == nil || s.ns.gen.cache.limit != 0 {
			t.Fatal("actual namespace page cache not disabled")
		}
		confirm()
		// Signed owned local requests use exact existing token encoding.
		creds := Credentials{AccessKeyID: "LOCAL1174ONLY", SecretAccessKey: "LocalOnlyGroupSeek1174DummySecret"}
		ts := httptest.NewServer(NewServer(s, creds, defaultRegion))
		cfg := syncClientConfig{Endpoint: ts.URL, Region: defaultRegion, Creds: creds}
		for _, w := range widths {
			p := fmt.Sprintf("w%04d/", w)
			for _, maxKeys := range []int{1, 2, 5, 128} {
				for _, start := range []string{"", p + "b/0003", p + "leaf0"} {
					groupSeek1174 = false
					a, e := s.ListObjectsV2("b", p, "/", start, maxKeys)
					if e != nil {
						t.Fatal(e)
					}
					groupSeek1174 = true
					b, e := s.ListObjectsV2("b", p, "/", start, maxKeys)
					if e != nil || !reflect.DeepEqual(norm(a), norm(b)) {
						t.Fatal("exact LIST page", phase, w, maxKeys, start, e)
					}
					q := url.Values{"list-type": {"2"}, "prefix": {p}, "delimiter": {"/"}, "max-keys": {fmt.Sprint(maxKeys)}}
					if start != "" {
						q.Set("continuation-token", encodeContinuationToken(start))
					}
					query := func(mode bool) []byte {
						groupSeek1174 = mode
						r, body, e := cfg.signAndDo(context.Background(), http.MethodGet, "/b?"+q.Encode(), nil, nil)
						if e != nil || r == nil || r.StatusCode != 200 {
							t.Fatal("signed local list", e)
						}
						return body
					}
					if !bytes.Equal(query(false), query(true)) {
						t.Fatal("exact signed local continuation response", phase, w, maxKeys, start)
					}
				}
			}
			// Independent full group/member set + exact continuation progress.
			for _, mode := range []bool{false, true} {
				groupSeek1174 = mode
				var found []string
				start := ""
				for j := 0; j < 8; j++ {
					a, e := s.ListObjectsV2("b", p, "/", start, 1)
					if e != nil {
						t.Fatal(e)
					}
					found = append(found, a.commonPrefixes...)
					for _, v := range a.contents {
						found = append(found, v.key)
					}
					if !a.truncated {
						break
					}
					if a.lastConsumedKey <= start {
						t.Fatal("nonadvancing cursor")
					}
					start = a.lastConsumedKey
				}
				want := []string{p + "a/", p + "b/", p + "c/", p + "d/", p + "leaf0", p + "leaf1"}
				sort.Strings(found)
				if !reflect.DeepEqual(want, found) {
					t.Fatal("independent group oracle", mode, w, found)
				}
			}
			for rot := range 4 {
				for arm := range 2 {
					mode := (rot+arm)%2 == 1
					groupSeek1174 = mode
					groupStats1174()
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					reads := s.ns.gen.reads.Load()
					cpu, at := groupCPU1174(), time.Now()
					for range 32 {
						page, e := s.ListObjectsV2("b", p, "/", "", 128)
						if e != nil || len(page.commonPrefixes) != 4 || len(page.contents) != 2 {
							t.Fatal("complete timing page", e)
						}
					}
					elapsed, used := time.Since(at), groupCPU1174()-cpu
					runtime.ReadMemStats(&b)
					st := groupStats1174()
					t.Logf("groupseek1174 phase=%s width=%d candidate=%t rot=%d cpu=%d wall=%d alloc=%d table_reads=%d counts=%v", phase, w, mode, rot, used, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, s.ns.gen.reads.Load()-reads, st)
				}
			}
		}
		ts.Close()
	}
	groupSeek1174 = false
}
