package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func graph271Sets(rr reachabilityResult) (map[[32]byte]int64, map[[32]byte]bool) {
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
func graph271Mark(t *testing.T, s *Store, reuse bool) (reachabilityResult, MaintReport) {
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

func TestBacklogGraph271SharedLeaves(t *testing.T) {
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
			if _, e = s.appendObject(appendRequest{bucket: "b", key: "log", size: int64(len(body))}, bytes.NewReader(body)); e != nil {
				t.Fatal(e)
			}
			tails := map[string][]byte{}
			var keys []string
			for i := 0; i < 8; i++ {
				key := fmt.Sprintf("copy/%02d", i)
				keys = append(keys, key)
				if _, _, e = s.CopyObject(CopyObjectRequest{SrcBucket: "b", SrcKey: "log", DstBucket: "b", DstKey: key, Directive: metadataDirectiveCopy}); e != nil {
					t.Fatal(e)
				}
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
			check := func(rr reachabilityResult) {
				c, m := graph271Sets(rr)
				full, e := s.reachabilityScan(false, nil)
				if e != nil || !full.OK() {
					t.Fatal(e, full.Issues)
				}
				fc, fm := graph271Sets(full)
				if !maps.Equal(c, fc) || !maps.Equal(m, fm) {
					t.Fatal("exact native graph set")
				}
			}
			initial, _ := graph271Mark(t, s, true)
			check(initial)
			for epoch := 0; epoch < 4; epoch++ {
				pruned := 0
				for i, key := range keys {
					p := (epoch*len(keys) + i) * 2048
					extra := raw[p : p+2048]
					if _, e = s.appendObject(appendRequest{bucket: "b", key: key, off: int64(len(body) + len(tails[key])), size: int64(len(extra))}, bytes.NewReader(extra)); e != nil {
						t.Fatal(e)
					}
					tails[key] = append(tails[key], extra...)
					keep := 0
					plan, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Key: key, KeepLast: &keep})
					if e != nil {
						t.Fatal(e)
					}
					if e = s.ApplyHistoryPrune(&plan); e != nil {
						t.Fatal(e)
					}
					pruned += plan.VersionsPruned
				}
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				at := time.Now()
				rr, rep := graph271Mark(t, s, true)
				wall := time.Since(at)
				runtime.ReadMemStats(&b)
				if !strings.HasPrefix(rep.GraphMark, "delta") || rep.GraphReads < len(keys) {
					t.Fatal("native changed graph", rep.GraphMark, pruned, rep.GraphReads)
				}
				check(rr)
				t.Logf("family=%s epoch=%d pruned=%d graph_reads=%d wall=%s alloc=%d objects=%d", filepath.Base(v.path), epoch, pruned, rep.GraphReads, wall, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
			}
			for _, key := range []string{keys[0], keys[len(keys)-1]} {
				ent, sm, e := s.headServed("b", key)
				if e != nil {
					t.Fatal(e)
				}
				h := sha256.New()
				want := sha256.New()
				want.Write(body)
				want.Write(tails[key])
				if e = s.eachServed(sm, 0, ent.size, func(b []byte) { h.Write(b) }); e != nil || !bytes.Equal(h.Sum(nil), want.Sum(nil)) {
					t.Fatal("actual full source", e)
				}
			}
			vfy, e := s.Verify(true)
			if e != nil || !vfy.OK() {
				t.Fatal(e, vfy.Issues)
			}
		})
	}
}
