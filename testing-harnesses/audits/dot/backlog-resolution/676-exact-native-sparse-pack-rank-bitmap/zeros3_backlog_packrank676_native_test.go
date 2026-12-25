package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

type pack673Object struct {
	data []byte
	sum  [32]byte
}

func pack673Load(t *testing.T, version string) map[string]pack673Object {
	f, e := os.Open(filepath.Join("/tmp/zs-ts528-corpus", version+".tgz"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	g, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer g.Close()
	tr := tar.NewReader(g)
	out := map[string]pack673Object{}
	for {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		if h.Typeflag != tar.TypeReg && h.Typeflag != tar.TypeRegA {
			continue
		}
		k := strings.TrimPrefix(h.Name, "package/")
		if k == h.Name || strings.Contains(k, "../") || h.Size < 0 || h.Size > 100<<20 {
			t.Fatal("unexpected release entry", k)
		}
		b, e := io.ReadAll(tr)
		if e != nil || int64(len(b)) != h.Size {
			t.Fatal(e)
		}
		if _, ok := out[k]; ok {
			t.Fatal("duplicate release member", k)
		}
		out[k] = pack673Object{b, sha256.Sum256(b)}
	}
	if _, e = io.Copy(io.Discard, g); e != nil {
		t.Fatal(e)
	}
	return out
}
func TestBacklogNativePackRank676(t *testing.T) {
	t.Setenv("ZEROS3_PLAN_CACHE", "64")
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	cur := map[string]pack673Object{}
	hist := map[string][]pack673Object{}
	for _, v := range []string{"3.9.10", "4.0.8", "4.3.2", "4.3.3"} {
		m := pack673Load(t, v)
		var keys []string
		for k := range m {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		for _, k := range keys {
			p := m[k]
			if old, ok := cur[k]; ok {
				hist[k] = append(hist[k], old)
			}
			done := s.beginOp()
			ing, e := s.ingestStream(bytes.NewReader(p.data), true, ingestOptions{size: int64(len(p.data)), overlapFlush: true})
			if e == nil {
				_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
			}
			done()
			if e != nil {
				t.Fatal(e)
			}
			cur[k] = p
		}
	}
	if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0); e != nil {
		t.Fatal(e)
	}
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: false, Order: "newest", Workers: 1, AllowDelta: true, AllowRep: true, MaxDepth: 3}, Profile: "archive", FastReencode: true, Locality: []int{0, 32}, JointPlacement: true, analyze: true}
	var prior OptimizeReport
	for rep := 0; rep < 3; rep++ {
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		at, ct := time.Now(), rank676CPU()
		r, e := s.AuthorityOptimize(t.Context(), pol)
		wall := time.Since(at)
		if e != nil || r.Failed != 0 {
			t.Fatal(e)
		}
		if rep > 0 && (r.Current != prior.Current || r.Planned != prior.Planned || r.Options != prior.Options || !reflect.DeepEqual(r.Changes, prior.Changes)) {
			t.Fatal("native stable plan mismatch")
		}
		prior = r
		runtime.ReadMemStats(&b)
		t.Logf("native_pack_rank rep=%d options=%d partitions=%d largest=%d optimize_wall=%s cpu=%s alloc=%d search_seconds=%.6f planned_bytes=%d", rep, r.Options, r.Partitions, r.LargestPartition, wall, rank676CPU()-ct, b.TotalAlloc-a.TotalAlloc, r.SearchSeconds, r.Planned.Bytes)
	}
	// Apply the selected native plan, then verify all original current/history.
	pol.analyze = false
	pol.Apply = true
	if r, e := s.AuthorityOptimize(t.Context(), pol); e != nil || r.Failed != 0 {
		t.Fatal("native apply", e)
	}
	if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0); e != nil {
		t.Fatal(e)
	}
	// Verify all original member bytes, including explicit prior versions.
	count := 0
	for k, p := range cur {
		ent, m, e := s.headServed("b", k)
		if e != nil || ent.size != int64(len(p.data)) {
			t.Fatal(k, e)
		}
		b, e := s.readServedRange(m, 0, ent.size)
		if e != nil || sha256.Sum256(b) != p.sum {
			t.Fatal(k, e)
		}
		count++
		hs, _, e := s.ListVersions("b", k)
		if e != nil {
			t.Fatal(e)
		}
		want := map[[32]byte]int{}
		for _, v := range hist[k] {
			want[v.sum]++
		}
		for _, v := range hs {
			m, e := s.servedManifest(v.manifestUUID, v.manifestSHA256)
			if e != nil {
				t.Fatal(e)
			}
			b, e := s.readServedRange(m, 0, m.man.TotalLength)
			if e != nil {
				t.Fatal(e)
			}
			sum := sha256.Sum256(b)
			if want[sum] <= 0 {
				t.Fatal("unexpected history", k)
			}
			want[sum]--
			count++
		}
		for _, n := range want {
			if n != 0 {
				t.Fatal("missing history", k)
			}
		}
	}
	if count != 688 {
		t.Fatal("expected full four-release sources", count)
	}
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal(e, v.Issues)
	}
	t.Logf("full current/history objects exact=%d", count)
}

func rank676CPU() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
