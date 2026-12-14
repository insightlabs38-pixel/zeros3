package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

type ma3163Stack [32]uintptr
type ma3163Counts struct{ objects, bytes int64 }
type ma3163Component struct {
	name     string
	n, bytes int64
}

func ma3163Snap() map[ma3163Stack]ma3163Counts {
	// MemProfile's allocation statistics can be two GC cycles old.
	for range 3 {
		runtime.GC()
	}
	goal, _ := runtime.MemProfile(nil, true)
	rows := make([]runtime.MemProfileRecord, goal+1024)
	n, ok := runtime.MemProfile(rows, true)
	if !ok {
		panic("allocation profile exceeded preallocated capacity")
	}
	out := make(map[ma3163Stack]ma3163Counts, n)
	for _, r := range rows[:n] {
		var stack ma3163Stack
		copy(stack[:], r.Stack())
		// The runtime keys profile buckets by stack AND allocation
		// size. Multiple records may have the same public stack, including
		// stacks shortened to 32 PCs. Aggregate before subtracting.
		v := out[stack]
		v.objects += r.AllocObjects
		v.bytes += r.AllocBytes
		out[stack] = v
	}
	return out
}

func ma3163ManifestStack(k ma3163Stack) (string, string) {
	iter := runtime.CallersFrames(k[:])
	top, last := "", ""
	direct, worker, codec := false, false, false
	for {
		fr, more := iter.Next()
		f := fr.Function
		if strings.HasSuffix(f, ".ma3163Snap") {
			return "", "measurement"
		}
		if f != "" && !strings.HasPrefix(f, "runtime.") {
			if top == "" {
				top = f
			}
			last = f
		}
		direct = direct || strings.HasSuffix(f, ".(*Store).manifestBytes")
		worker = worker || strings.Contains(f, ".parallelFor") || strings.Contains(f, "prefetch")
		codec = codec || strings.Contains(f, "auth") || strings.Contains(strings.ToLower(f), "decode") || strings.Contains(f, "readPacked")
		if !more {
			break
		}
	}
	class := "other"
	if direct {
		class = "direct"
	} else if worker && codec {
		class = "worker_stack"
	}
	return top + "|" + last, class
}

//go:noinline
func ma3163ProfileSizeClass(n int) []byte { return make([]byte, n) }

//go:noinline
func ma3163TwoSizeFixture() [][]byte {
	out := make([][]byte, 0, 2)
	for _, n := range [...]int{262144, 524288} {
		out = append(out, ma3163ProfileSizeClass(n))
	}
	return out
}

func TestMA3163AggregatesSameStackSizeClasses(t *testing.T) {
	pre := ma3163Snap()
	held := ma3163TwoSizeFixture()
	post := ma3163Snap()
	var combined int64
	for k, v := range post {
		frames := runtime.CallersFrames(k[:])
		first, _ := frames.Next()
		if strings.HasSuffix(first.Function, ".ma3163ProfileSizeClass") {
			combined += v.bytes - pre[k].bytes
		}
	}
	runtime.KeepAlive(held)
	if combined != 786432 {
		t.Fatalf("same stack's two allocation sizes: got %d", combined)
	}
	t.Logf("MA3163 exact aggregated same-stack bytes=%d", combined)
}
func TestMA3163ReleaseAllocationAttribution(t *testing.T) {
	if runtime.MemProfileRate != 1 {
		t.Fatal("full-rate profiler must be set at process start")
	}
	root := os.Getenv("MA3163_FIXTURES")
	if root == "" {
		t.Fatal("missing verified release source")
	}
	l := newAuthLab(t)
	keys := []string{"curl-8.23.0.tar.gz", "curl-8.24.0.tar.gz"}
	for _, key := range keys {
		f, e := os.Open(filepath.Join(root, "lr735", "fixture", key))
		mustOK(t, e)
		gr, e := gzip.NewReader(f)
		mustOK(t, e)
		data, e := io.ReadAll(io.LimitReader(gr, 64<<20))
		mustOK(t, e)
		mustOK(t, gr.Close())
		mustOK(t, f.Close())
		if len(data) < 1<<20 || len(data) >= 64<<20 {
			t.Fatal("unexpected source size")
		}
		l.put(key, data)
	}
	mustOK(t, l.s.ensureFeature(agFeature))
	p := df3Policy("joint-no-cohort")
	p.Oracle = false
	p.MigrationWeight = .20
	r, e := l.s.AuthorityOptimize(t.Context(), p)
	mustOK(t, e)
	if r.Failed != 0 || r.Applied == 0 || r.Planned.Deltas == 0 {
		t.Fatal("no actual stored delta")
	}
	l.close()
	l.open()
	var key string
	for _, k := range keys {
		rec, e := l.s.authLoad(sha256.Sum256(l.want[k]))
		mustOK(t, e)
		if rec != nil && rec.Form == authFormDelta {
			key = k
			break
		}
	}
	if key == "" {
		t.Fatal("no selected authoritative source")
	}
	man, want := l.man(key), l.want[key]
	for i := 0; i < 2; i++ {
		b, e := l.s.manifestBytes(man)
		mustOK(t, e)
		if !bytes.Equal(b, want) {
			t.Fatal("warm bytes differ")
		}
	}
	for j := -1; j < 2; j++ {
		pre := ma3163Snap()
		var before, after runtime.MemStats
		var b []byte
		var failure error
		runtime.ReadMemStats(&before)
		if j >= 0 {
			b, failure = l.s.manifestBytes(man)
		}
		runtime.ReadMemStats(&after)
		mustOK(t, failure)
		if j >= 0 && !bytes.Equal(b, want) {
			t.Fatal("exact materialized source differs")
		}
		post := ma3163Snap()
		sizes := map[string]int64{}
		a := map[string]ma3163Component{}
		for k, v := range post {
			old := pre[k]
			delta := v.bytes - old.bytes
			if delta <= 0 {
				continue
			}
			top, class := ma3163ManifestStack(k)
			if class == "measurement" {
				continue
			}
			sizes[class] += delta
			m := class + ":" + top
			c := a[m]
			c.name = m
			c.n += v.objects - old.objects
			c.bytes += delta
			a[m] = c
		}
		total := int64(after.TotalAlloc - before.TotalAlloc)
		attributed := sizes["direct"] + sizes["worker_stack"] + sizes["other"]
		if j >= 0 && (total <= 0 || sizes["direct"] < int64(len(b)) || attributed*100 < total*80 || attributed*100 > total*115) {
			t.Fatalf("unstable materialization capture: bytes=%d direct=%d workers=%d other=%d total=%d", len(b), sizes["direct"], sizes["worker_stack"], sizes["other"], total)
		}
		var ranked []ma3163Component
		for _, entry := range a {
			ranked = append(ranked, entry)
		}
		slices.SortFunc(ranked, func(a, b ma3163Component) int {
			if a.bytes > b.bytes {
				return -1
			}
			if a.bytes < b.bytes {
				return 1
			}
			return strings.Compare(a.name, b.name)
		})
		for _, entry := range ranked[:min(16, len(ranked))] {
			t.Logf("MA3163_STACK arm=%d alloc=%d objects=%d where=%s", j, entry.bytes, entry.n, entry.name)
		}
		t.Logf("MA3163_LANE arm=%d body=%d total=%d direct=%d worker_stacks=%d other=%d", j, len(b), total, sizes["direct"], sizes["worker_stack"], sizes["other"])
	}
	t.Log("MA3163 exact fully profiled materializations=2")
}
