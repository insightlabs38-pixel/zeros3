package main

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func graph268Sets(rr reachabilityResult) (map[[32]byte]int64, map[[32]byte]bool) {
	l := rr.liveSet()
	c := map[[32]byte]int64{}
	m := map[[32]byte]bool{}
	for i, k := range l.chunks.keys {
		c[k] = l.chunks.lens[i]
	}
	for _, k := range l.manifests.keys {
		m[k] = true
	}
	if g := l.g; g != nil {
		for i, k := range g.chunks.keys {
			if g.chunks.cnt[i] > 0 {
				c[k] = g.chunks.lens[i]
			}
		}
		for i, k := range g.mans.keys {
			if g.mans.cnt[i] > 0 {
				m[k] = true
			}
		}
	}
	return c, m
}
func graph268Mark(t *testing.T, s *Store, reuse bool) (reachabilityResult, MaintReport) {
	t.Helper()
	s.maintMu.Lock()
	defer s.maintMu.Unlock()
	ep, e := s.maintBegin()
	if e != nil {
		t.Fatal(e)
	}
	defer s.maintEnd(ep)
	end, _ := s.journalEnd()
	mans, parts, e := s.journalRoots(ep.jOff, end, ep.jSeq)
	if e != nil {
		t.Fatal(e)
	}
	opt := defaultMaintOptions()
	opt.reuse = reuse
	var rep MaintReport
	rr, e := s.markLive(ep, &maintMark{ep: ep, mans: mans, parts: parts, jEnd: end}, opt, nil, &rep)
	if e != nil || !rr.OK() {
		t.Fatal("native mark", e, rr.Issues)
	}
	return rr, rep
}

func TestBacklogGraph268Native(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, v := range []struct {
		path string
		size int
	}{
		{"ingest84/corpus/real-cldr-crd-concat", 32 << 20},
		{"exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3", 128 << 20},
	} {
		t.Run(filepath.Base(v.path), func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(root, v.path))
			if e != nil {
				t.Fatal(e)
			}
			body := make([]byte, v.size)
			for off := 0; off < len(body); {
				off += copy(body[off:], raw)
			}
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			ent, e := s.appendObject(appendRequest{bucket: "b", key: "log", size: int64(len(body))}, bytes.NewReader(body))
			if e != nil {
				t.Fatal(e)
			}
			for i := 0; i < 12; i++ {
				key := fmt.Sprintf("copy/%02d", i)
				if _, _, e = s.CopyObject(CopyObjectRequest{SrcBucket: "b", SrcKey: "log", DstBucket: "b", DstKey: key, Directive: metadataDirectiveCopy}); e != nil {
					t.Fatal(e)
				}
				extra := raw[i*1024 : (i+1)*1024]
				ent, e = s.appendObject(appendRequest{bucket: "b", key: "log", off: ent.size, size: int64(len(extra))}, bytes.NewReader(extra))
				if e != nil {
					t.Fatal(e)
				}
				body = append(body, extra...)
			}
			s.sealSegments()
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			rr, _ := graph268Mark(t, s, true)
			check := func(rr reachabilityResult) {
				a, b := graph268Sets(rr)
				full, e := s.reachabilityScan(false, nil)
				if e != nil || !full.OK() {
					t.Fatal(e, full.Issues)
				}
				c, d := graph268Sets(full)
				if !maps.Equal(a, c) || !maps.Equal(b, d) {
					t.Fatal("exact native live set")
				}
			}
			check(rr)
			for epoch := 0; epoch < 8; epoch++ {
				if e = s.DeleteObject("b", fmt.Sprintf("copy/%02d", epoch)); e != nil {
					t.Fatal(e)
				}
				extra := raw[(epoch+12)*1024 : (epoch+13)*1024]
				ent, e = s.appendObject(appendRequest{bucket: "b", key: "log", off: ent.size, size: int64(len(extra))}, bytes.NewReader(extra))
				if e != nil {
					t.Fatal(e)
				}
				body = append(body, extra...)
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				at := time.Now()
				rr, rep := graph268Mark(t, s, true)
				d := time.Since(at)
				runtime.ReadMemStats(&b)
				if !strings.HasPrefix(rep.GraphMark, "delta") {
					t.Fatal("actual incremental graph required", rep.GraphMark)
				}
				check(rr)
				t.Logf("family=%s epoch=%d native_graph=%s wall=%s alloc=%d objects=%d", filepath.Base(v.path), epoch, rep.GraphMark, d, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
			}
			_, sm, e := s.headServed("b", "log")
			if e != nil {
				t.Fatal(e)
			}
			got, e := s.readServedRange(sm, 0, int64(len(body)))
			if e != nil || !bytes.Equal(got, body) {
				t.Fatal("actual whole", e)
			}
			verify, e := s.Verify(true)
			if e != nil || !verify.OK() {
				t.Fatal(e, verify.Issues)
			}
		})
	}
}
