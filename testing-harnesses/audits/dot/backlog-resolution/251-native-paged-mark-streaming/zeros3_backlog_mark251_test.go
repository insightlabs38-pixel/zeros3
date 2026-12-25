package main

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

type mark251Root struct {
	id  string
	sha [32]byte
}

func mark251Sets(rr reachabilityResult) (map[[32]byte]int64, map[[32]byte]bool) {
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
func mark251Mark(t *testing.T, s *Store, reuse bool) (reachabilityResult, MaintReport) {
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
func TestBacklogMark251Paged(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, v := range []struct {
		path string
		size int
	}{
		{"ingest84/corpus/real-cldr-crd-concat", 32 << 20},
		{"exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3", 128 << 20},
	} {
		t.Run(filepath.Base(v.path), func(t *testing.T) {
			src, e := os.ReadFile(filepath.Join(root, v.path))
			if e != nil {
				t.Fatal(e)
			}
			body := make([]byte, v.size)
			for off := 0; off < len(body); {
				off += copy(body[off:], src)
			}
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			o, e := s.appendObject(appendRequest{bucket: "b", key: "log", size: int64(len(body))}, bytes.NewReader(body))
			if e != nil {
				t.Fatal(e)
			}
			var keys []string
			for i := 0; i < 24; i++ {
				k := fmt.Sprintf("copy/%02d", i)
				if _, _, e = s.CopyObject(CopyObjectRequest{SrcBucket: "b", SrcKey: "log", DstBucket: "b", DstKey: k, Directive: metadataDirectiveCopy}); e != nil {
					t.Fatal(e)
				}
				keys = append(keys, k)
				data := src[i*1024 : (i+1)*1024]
				o, e = s.appendObject(appendRequest{bucket: "b", key: "log", off: o.size, size: int64(len(data))}, bytes.NewReader(data))
				if e != nil {
					t.Fatal(e)
				}
				body = append(body, data...)
			}
			keys = append(keys, "log")
			s.sealSegments()
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			roots := make([]mark251Root, 0, len(keys))
			rows, nodes := 0, 0
			for _, k := range keys {
				ent, _, e := s.headServed("b", k)
				if e != nil {
					t.Fatal(e)
				}
				data, e := s.loadManifestBytes(ent.manifestUUID, ent.manifestSHA256)
				if e != nil || !isPagedManifest(data) {
					t.Fatal("actual native paged root", k, e)
				}
				m := s.analyzeManifest251Stock(ent.manifestUUID, ent.manifestSHA256, nil)
				n := s.analyzeManifest(ent.manifestUUID, ent.manifestSHA256, nil)
				if !m.ok || !reflect.DeepEqual(m, n) {
					t.Fatal("exact complete mark mismatch", k, len(m.ends), len(n.ends))
				}
				rows += len(m.ends)
				nodes += len(m.nodes)
				roots = append(roots, mark251Root{ent.manifestUUID, ent.manifestSHA256})
			}
			t.Logf("family=%s initial_bytes=%d actual_roots=%d rows=%d node_occurrences=%d", filepath.Base(v.path), v.size, len(roots), rows, nodes)
			for _, shared := range []bool{false, true} {
				for rep := 0; rep < 4; rep++ {
					for _, stream := range []bool{rep%2 == 1, rep%2 == 0} {
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						at := time.Now()
						var h *packHandles
						if shared {
							h = &packHandles{}
						}
						for _, r := range roots {
							var m *reachManifest
							if stream {
								m = s.analyzeManifest(r.id, r.sha, h)
							} else {
								m = s.analyzeManifest251Stock(r.id, r.sha, h)
							}
							if !m.ok {
								t.Fatal(m.issues)
							}
							runtime.KeepAlive(m)
						}
						if h != nil {
							h.close()
						}
						wall := time.Since(at)
						runtime.ReadMemStats(&b)
						t.Logf("family=%s rep=%d stream=%t shared=%t rows=%d wall=%s alloc=%d", filepath.Base(v.path), rep, stream, shared, rows, wall, b.TotalAlloc-a.TotalAlloc)
					}
				}
			}
			// Concurrent native analyzers own their pack handles/scan memo.
			var wg sync.WaitGroup
			for w := 0; w < 4; w++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					h := &packHandles{}
					defer h.close()
					for _, r := range roots[w : w+4] {
						a := s.analyzeManifest251Stock(r.id, r.sha, h)
						b := s.analyzeManifest(r.id, r.sha, h)
						if !a.ok || !reflect.DeepEqual(a, b) {
							t.Errorf("concurrent mark differs: %s", r.id)
							return
						}
					}
				}()
			}
			wg.Wait()
			rr, rep := mark251Mark(t, s, true)
			if !strings.HasPrefix(rep.GraphMark, "rebuild") {
				t.Logf("first graph mark %s", rep.GraphMark)
			}
			c, m := mark251Sets(rr)
			full, e := s.reachabilityScan(false, nil)
			if e != nil || !full.OK() {
				t.Fatal(e, full.Issues)
			}
			fc, fm := mark251Sets(full)
			if !maps.Equal(c, fc) || !maps.Equal(m, fm) {
				t.Fatal("initial live graph")
			}
			if e = s.DeleteObject("b", keys[0]); e != nil {
				t.Fatal(e)
			}
			tail := []byte("mark-delta tail")
			if _, e = s.appendObject(appendRequest{bucket: "b", key: "log", off: int64(len(body)), size: int64(len(tail))}, bytes.NewReader(tail)); e != nil {
				t.Fatal(e)
			}
			body = append(body, tail...)
			rr, rep = mark251Mark(t, s, true)
			full, e = s.reachabilityScan(false, nil)
			if e != nil || !full.OK() {
				t.Fatal(e, full.Issues)
			}
			c, m = mark251Sets(rr)
			fc, fm = mark251Sets(full)
			if !maps.Equal(c, fc) || !maps.Equal(m, fm) {
				t.Fatal("incremental live graph")
			}
			t.Logf("family=%s graph=%s exact_live_chunks=%d exact_live_manifests=%d", filepath.Base(v.path), rep.GraphMark, len(c), len(m))
			vfy, e := s.Verify(true)
			if e != nil || !vfy.OK() {
				t.Fatal(e, vfy.Issues)
			}
			_, sm, e := s.headServed("b", "log")
			if e != nil {
				t.Fatal(e)
			}
			got, e := s.readServedRange(sm, 0, int64(len(body)))
			if e != nil || !bytes.Equal(got, body) {
				t.Fatal("native whole body", e)
			}
		})
	}
}
