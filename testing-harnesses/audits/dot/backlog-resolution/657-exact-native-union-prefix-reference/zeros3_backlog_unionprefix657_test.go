package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var use657 atomic.Bool
var seen657, eligible657, reused657, reusedBytes657 atomic.Int64

// Test-only exact prefix geometry check. Only the immediately preceding, exclusively
// held index is considered. Combined table density and all virtual offsets must remain
// identical, and no previous table may be exposed to another goroutine.
func unionLayout657(prev *dwDcoreIndex, bases [][]byte, p dwDcoreParams) (*dwDcoreIndex, bool) {
	if prev == nil || len(prev.bases)+1 != len(bases) || prev.p != p {
		return nil, false
	}
	for i, b := range prev.bases {
		if len(b) != len(bases[i]) || (len(b) > 0 && &b[0] != &bases[i][0]) {
			return nil, false
		}
	}
	sizes := make([]int64, len(bases))
	for i, b := range bases {
		sizes[i] = int64(len(b))
	}
	starts, total, e := dwDcore_layout(sizes)
	if e != nil || p.Step > 0 && total > dwDcore_stepMaxSize {
		return nil, false
	}
	x := &dwDcoreIndex{p: p, bases: bases, starts: starts, total: total}
	x.density()
	if prev.step != x.step || prev.nbits != x.nbits || len(prev.table) != 1<<x.tableBits() || !slices.Equal(prev.starts, x.starts[:len(prev.starts)]) {
		return nil, false
	}
	return x, true
}
func unionBuild657(prev *dwDcoreIndex, bases [][]byte, p dwDcoreParams) (*dwDcoreIndex, error) {
	seen657.Add(1)
	x, ok := unionLayout657(prev, bases, p)
	if ok {
		eligible657.Add(1)
	}
	if !ok || !use657.Load() {
		return dwDcoreBuildIndex(bases, p)
	}
	reused657.Add(1)
	reusedBytes657.Add(prev.total)
	// No copies of the table or changes to prior insertion/drop order.
	prev.bases, prev.starts, prev.total = x.bases, x.starts, x.total
	i := len(bases) - 1
	if prev.step > 0 {
		prev.indexStep(i, bases[i], 1)
	} else {
		prev.indexBase(i, bases[i])
	}
	return prev, nil
}
func cpu657() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func source657(t *testing.T) [][]byte {
	root := os.Getenv("ZEROS3_BACKLOG_657_ROOT")
	var out [][]byte
	for _, name := range []string{"wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt", "wholetrace47/corpus/8ac0aa78d7a14b41367e2120a29530ae62e2fdc3.go.txt", "elf116-corpus/rg-14.1.1.elf", "elf116-corpus/rg-15.0.0.elf", "elf116-corpus/rg-15.1.0.elf", "ingest84/corpus/real-cldr-crd-concat"} {
		b, e := os.ReadFile(filepath.Join(root, name))
		if e != nil || len(b) < 512<<10 {
			t.Fatal(name, e, len(b))
		}
		out = append(out, b)
		t.Logf("source name=%s bytes=%d sha=%x", name, len(b), sha256.Sum256(b))
	}
	return out
}
func TestBacklogUnionPrefixExact657(t *testing.T) {
	src := source657(t)
	use657.Store(true)
	defer use657.Store(false)
	for _, step := range []int{0, 16, 64} {
		p := dwDcoreDefaultParams()
		p.Step = step
		for _, n := range []int{256 << 10, 512 << 10, 1024 << 10} {
			bases := [][]byte{src[0][:n], src[1][:n], src[3][:n], src[6][:n]}
			target := append(append(append(bytes.Clone(bases[0][:n/4]), bases[1][n/4:n/2]...), bases[2][n/2:3*n/4]...), bases[3][3*n/4:]...)
			var prev *dwDcoreIndex
			for i := 2; i <= 4; i++ {
				fresh, e := dwDcoreBuildIndex(bases[:i], p)
				if e != nil {
					t.Fatal(e)
				}
				x, e := unionBuild657(prev, bases[:i], p)
				if e != nil {
					t.Fatal(e)
				}
				if !reflect.DeepEqual(x, fresh) {
					t.Fatal("exact table, bloom, density, drops, order", step, n, i)
				}
				for _, l := range []int{0, 32} {
					if !reflect.DeepEqual(x.MatchLocal(target, l), fresh.MatchLocal(target, l)) {
						t.Fatal("exact program", step, n, i, l)
					}
				}
				prev = x
			}
		}
	}
	t.Logf("direct exact seen=%d eligible=%d reused=%d bytes_hashed_avoided=%d", seen657.Load(), eligible657.Load(), reused657.Load(), reusedBytes657.Load())
}
func TestBacklogUnionPrefixNative657(t *testing.T) {
	src := source657(t)
	defer use657.Store(false)
	// Chronological actual complete files and controlled complementary target built from
	// exact source slices. All native logical bodies are committed and independently verified.
	var composed [][]byte
	for _, i := range []int{0, 3, 6, 1} {
		composed = append(composed, src[i][:512<<10])
	}
	var target []byte
	for _, b := range composed {
		target = append(target, b[:192<<10]...)
	}
	composed = append(composed, target)
	for _, f := range []struct {
		name string
		data [][]byte
	}{
		{"go-actual", src[:3]}, {"elf-actual", src[3:6]}, {"controlled-complement", composed},
	} {
		t.Run(f.name, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			s.writeBinaryManifests = true
			if e = s.ensureFeature(agFeature); e != nil {
				t.Fatal(e)
			}
			for i, b := range f.data {
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", fmt.Sprintf("v/%d", i), ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
			}
			for _, mode := range []string{"sketch", "region"} {
				pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: false, AllowDelta: true, Order: "oldest", MaxBases: 4, Candidates: 4, Workers: 2, MaxDepth: 3}, Profile: "archive", Discovery: mode, Locality: []int{0, 32}, FastReencode: true, analyze: true}
				pol.noPlanCache = true
				var gold *OptimizeReport
				for round := 0; round < 2; round++ {
					for j := 0; j < 2; j++ {
						arm := (round + j) % 2
						use657.Store(arm == 1)
						seen657.Store(0)
						eligible657.Store(0)
						reused657.Store(0)
						reusedBytes657.Store(0)
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						cpu, start := cpu657(), time.Now()
						v, e := s.AuthorityOptimize(t.Context(), pol)
						used, wall := cpu657()-cpu, time.Since(start)
						runtime.ReadMemStats(&b)
						if e != nil || v.Failed != 0 {
							t.Fatal("native analysis", e, v.Failed)
						}
						if gold == nil {
							gold = &v
						} else if v.Current != gold.Current || v.Planned != gold.Planned || v.Options != gold.Options || !reflect.DeepEqual(v.Changes, gold.Changes) {
							t.Fatal("exact native optimizer plan")
						}
						t.Logf("union_prefix profile=%s discovery=%s arm=%d round=%d options=%d planned=%d seen=%d eligible=%d reused=%d bytes_hashed_avoided=%d cpu=%s wall=%s allocation=%d", f.name, mode, arm, round, v.Options, v.Planned.Bytes, seen657.Load(), eligible657.Load(), reused657.Load(), reusedBytes657.Load(), used, wall, b.TotalAlloc-a.TotalAlloc)
					}
				}
			}
			for i, b := range f.data {
				o447Check(t, s, fmt.Sprintf("v/%d", i), b)
			}
			o447Deep(t, s)
		})
	}
}
