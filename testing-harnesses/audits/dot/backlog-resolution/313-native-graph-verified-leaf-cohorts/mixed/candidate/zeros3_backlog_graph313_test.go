package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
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
func graph271Mark(t *testing.T, s *Store, reuse, track bool) (reachabilityResult, MaintReport) {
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
	var tg *tierTargets
	if track {
		opt.Placement = true
		rep.Placement = &PlacementReport{}
		tg, _ = s.maintPlacementTargets(rep.Placement)
		if tg == nil {
			t.Fatal("tier targets", rep.Placement.PolicyError)
		}
	}
	rr, e := s.markLive(ep, &maintMark{ep: ep, mans: mans, parts: parts, jEnd: end}, opt, tg, &rep)
	if e != nil || !rr.OK() {
		t.Fatal("native mark", e, rr.Issues)
	}
	return rr, rep
}

func graph313Digest(g *liveGraph) [32]byte {
	g.mu.RLock()
	defer g.mu.RUnlock()
	type row struct {
		key   [32]byte
		count uint32
		n     int64
		hw    tierHW
	}
	var rows []row
	for i, k := range g.chunks.keys {
		if g.chunks.cnt[i] > 0 {
			v := row{key: k, count: g.chunks.cnt[i], n: g.chunks.lens[i]}
			if g.tiers != nil {
				v.hw = g.chunks.hw[i]
			}
			rows = append(rows, v)
		}
	}
	slices.SortFunc(rows, func(a, b row) int { return bytes.Compare(a.key[:], b.key[:]) })
	h := sha256.New()
	for _, v := range rows {
		h.Write(v.key[:])
		b := binary.LittleEndian.AppendUint32(nil, v.count)
		b = binary.LittleEndian.AppendUint64(b, uint64(v.n))
		b = binary.LittleEndian.AppendUint32(b, v.hw[0])
		b = binary.LittleEndian.AppendUint32(b, v.hw[1])
		h.Write(b)
	}
	return [32]byte(h.Sum(nil))
}
func graph313CPU() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogGraph313SharedLeaves(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, v := range []struct {
		path  string
		size  int
		keys  int
		track bool
	}{
		{"ingest84/corpus/real-cldr-crd-concat", 32 << 20, 16, false},
		{"ingest84/corpus/real-cldr-crd-concat", 32 << 20, 16, true},
		{"ingest84/corpus/real-cldr-crd-concat", 32 << 20, 1, false},
		{"exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3", 128 << 20, 24, false},
		{"exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3", 128 << 20, 24, true},
	} {
		t.Run(fmt.Sprintf("%s-%d-%t", filepath.Base(v.path), v.keys, v.track), func(t *testing.T) {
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
			for i := 0; i < v.keys; i++ {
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
			if v.track {
				if e = saveTierPolicy(dir, tierPolicy{rules: []tierPolicyRule{{Scope: "current", Bucket: "b", Prefix: "copy/0", Tier: "cold"}, {Scope: "current", Bucket: "b", Prefix: "copy/1", Tier: "warm"}}}); e != nil {
					t.Fatal(e)
				}
			}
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
			initial, _ := graph271Mark(t, s, true, v.track)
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
				cp := graph313CPU()
				rr, rep := graph271Mark(t, s, true, v.track)
				wall := time.Since(at)
				cpu := graph313CPU() - cp
				runtime.ReadMemStats(&b)
				if !strings.HasPrefix(rep.GraphMark, "delta") || rep.GraphReads < len(keys) {
					t.Fatal("native changed graph", rep.GraphMark, pruned, rep.GraphReads)
				}
				check(rr)
				t.Logf("family=%s keys=%d track=%t epoch=%d pruned=%d graph_reads=%d counts=%x wall=%s cpu=%s alloc=%d objects=%d", filepath.Base(v.path), v.keys, v.track, epoch, pruned, rep.GraphReads, graph313Digest(s.graph), wall, cpu, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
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
			aud, rep := graph271Mark(t, s, false, v.track)
			check(aud)
			if strings.HasPrefix(rep.GraphAudit, "audit:") {
				t.Fatal(rep.GraphAudit)
			}
			vfy, e := s.Verify(true)
			if e != nil || !vfy.OK() {
				t.Fatal(e, vfy.Issues)
			}
		})
	}
}
