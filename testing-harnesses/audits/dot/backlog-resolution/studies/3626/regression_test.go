package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"testing"
	"time"
)

type planTraceEvent3626 struct {
	Pass                         int
	Kind                         byte
	Key                          [32]byte
	Act                          string
	Raw, Z                       int
	Lookup, Elapsed, Compression time.Duration
	Ambiguous                    bool
}
type planTraceMiss3626 struct {
	At    time.Time
	Count int
}

var planTrace3626 struct {
	sync.Mutex
	Pass   int
	Events []planTraceEvent3626
	Miss   map[string]planTraceMiss3626
}

func backlogPlanGet3626(kind byte, key [32]byte, hit bool, elapsed time.Duration) {
	planTrace3626.Lock()
	defer planTrace3626.Unlock()
	if planTrace3626.Pass == 0 {
		return
	}
	k := rgPlanName(kind, key)
	act := "hit"
	if !hit {
		act = "miss"
		m := planTrace3626.Miss[k]
		if m.Count == 0 {
			m.At = time.Now()
		}
		m.Count++
		planTrace3626.Miss[k] = m
	}
	planTrace3626.Events = append(planTrace3626.Events, planTraceEvent3626{Pass: planTrace3626.Pass, Kind: kind, Key: key, Act: act, Lookup: elapsed})
}
func backlogPlanPut3626(kind byte, key [32]byte, raw, z int, begin time.Time, compression time.Duration) {
	planTrace3626.Lock()
	defer planTrace3626.Unlock()
	if planTrace3626.Pass == 0 {
		return
	}
	k := rgPlanName(kind, key)
	m := planTrace3626.Miss[k]
	delete(planTrace3626.Miss, k)
	x := planTraceEvent3626{Pass: planTrace3626.Pass, Kind: kind, Key: key, Act: "prepared-put", Raw: raw, Z: z, Compression: compression, Ambiguous: m.Count != 1}
	if m.Count == 1 && !begin.Before(m.At) {
		x.Elapsed = begin.Sub(m.At)
	} else {
		x.Ambiguous = true
	}
	planTrace3626.Events = append(planTrace3626.Events, x)
}

func TestBacklogNativePlanCostTrace3626(t *testing.T) {
	base := "/workspace/scratch/59970b1bf780"
	root0 := filepath.Join(base, "zs-go126-3572/go/src")
	root1 := filepath.Join(base, "zs-dot.xdz0Ui/toolchain/go/src")
	var all []string
	for _, sub := range []string{"cmd/compile/internal/ssa", "cmd/link/internal/ld", "net/http", "encoding/json", "fmt", "go/types"} {
		paths, e := filepath.Glob(filepath.Join(root0, sub, "*.go"))
		if e != nil {
			t.Fatal(e)
		}
		picked := 0
		for _, p := range paths {
			if picked >= 12 {
				break
			}
			rel, e := filepath.Rel(root0, p)
			if e != nil {
				t.Fatal(e)
			}
			a, e := os.ReadFile(p)
			if e != nil {
				t.Fatal(e)
			}
			b, e := os.ReadFile(filepath.Join(root1, rel))
			if e != nil || len(a) < 4096 || len(b) < 4096 || bytes.Equal(a, b) {
				continue
			}
			all = append(all, rel)
			picked++
		}
	}
	if len(all) < 32 {
		t.Fatal("changed actual source path count", len(all))
	}
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("plan-trace"); e != nil {
		t.Fatal(e)
	}
	// All versions are genuine exact file bytes from pinned toolchain sources;
	// cohort ordering deliberately chosen to produce distinct scoped phases.
	for i, p := range all {
		for _, rt := range []string{root0, root1} {
			raw, e := os.ReadFile(filepath.Join(rt, p))
			if e != nil {
				t.Fatal(e)
			}
			if len(raw) > 128<<10 {
				raw = raw[:128<<10]
			}
			changes := []TransactionChange{{Put: fmt.Sprintf("s3://plan-trace/g%d/k-%03d", i%3, i), Base64: raw}}
			if _, e = s.Transact(ctx, TransactionRequest{Version: 1, Do: changes}); e != nil {
				t.Fatal(e)
			}
		}
	}
	// Scoped and full passes record actual native lookup and analysis events.
	// Preparing a put is not proof the entry was admitted; stored segment bytes
	// and verified native plan equality are recorded separately.
	var snapshots []planTraceSnapshot3626
	var planned int64
	var options int
	for i, prefix := range []string{"g0/", "g1/", "g0/", "g2/", ""} {
		planTrace3626.Lock()
		planTrace3626.Pass = i + 1
		planTrace3626.Miss = map[string]planTraceMiss3626{}
		planTrace3626.Unlock()
		pol := OptimizePolicy{AuthPolicy: AuthPolicy{Bucket: "plan-trace", Prefix: prefix, Workers: 1, AllowDelta: true, Candidates: 4, MinObject: 4096, MaxBases: 1}, Profile: "archive", Algorithm: "local"}
		rep, e := s.AuthorityOptimize(ctx, pol)
		if e != nil {
			t.Fatal(e)
		}
		if i == 0 {
			planned = rep.Planned.Bytes
			options = rep.Options
		}
		if i == 2 && (planned != rep.Planned.Bytes || options != rep.Options) {
			t.Fatal("same scoped planning result drift", planned, rep.Planned.Bytes, options, rep.Options)
		}
		if rep.Reuse == nil {
			t.Fatal("native cache inactive")
		}
		t.Logf("pass=%d prefix=%q options=%d planned=%d elapsed=%.3f cache bytes=%d entries=%d written=%d skipped=%d", i+1, prefix, rep.Options, rep.Planned.Bytes, rep.Seconds, rep.Reuse.Bytes, rep.Reuse.Entries, rep.Reuse.Written, rep.Reuse.Skipped)
		snap, e := planTraceSnapshotRead3626(s.root, i+1)
		if e != nil {
			t.Fatal(e)
		}
		snapshots = append(snapshots, snap)
		raw, e := json.Marshal(snapshots)
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile("/tmp/zs-resume/studies/3626/out/physical-snapshots.json", raw, 0600); e != nil {
			t.Fatal(e)
		}
		t.Logf("pass=%d actual cache file groups=%d", i+1, len(snap.Files))
	}
	planTrace3626.Lock()
	planTrace3626.Pass = 0
	events := append([]planTraceEvent3626(nil), planTrace3626.Events...)
	planTrace3626.Unlock()
	verified, e := s.Verify(true)
	if e != nil || !verified.OK() {
		t.Fatal("native deep", e, verified)
	}
	if len(events) == 0 {
		t.Fatal("no actual plan cache trace")
	}
	type aggregate struct {
		Hit, Miss, Prepared, UniqueTimed, Ambiguous, Bytes int
		Timed, Compress, Lookup                            []int64
	}
	groups := map[string]*aggregate{}
	hits, misses := 0, 0
	for _, x := range events {
		k := string(x.Kind)
		g := groups[k]
		if g == nil {
			g = &aggregate{}
			groups[k] = g
		}
		switch x.Act {
		case "hit":
			g.Hit++
			hits++
			g.Lookup = append(g.Lookup, int64(x.Lookup))
		case "miss":
			g.Miss++
			misses++
		case "prepared-put":
			g.Prepared++
			g.Bytes += x.Z
			g.Compress = append(g.Compress, int64(x.Compression))
			if x.Ambiguous {
				g.Ambiguous++
			} else {
				g.UniqueTimed++
				g.Timed = append(g.Timed, int64(x.Elapsed))
			}
		}
	}
	for k, g := range groups {
		sort.Slice(g.Timed, func(i, j int) bool { return g.Timed[i] < g.Timed[j] })
		sort.Slice(g.Compress, func(i, j int) bool { return g.Compress[i] < g.Compress[j] })
		sort.Slice(g.Lookup, func(i, j int) bool { return g.Lookup[i] < g.Lookup[j] })
		med := func(xs []int64) int64 {
			if len(xs) == 0 {
				return 0
			}
			return xs[len(xs)/2]
		}
		t.Logf("kind=%q hits=%d misses=%d prepared=%d unique=%d ambiguous=%d compressed=%d median preparation elapsed=%dns compression=%dns lookup=%dns", k, g.Hit, g.Miss, g.Prepared, g.UniqueTimed, g.Ambiguous, g.Bytes, med(g.Timed), med(g.Compress), med(g.Lookup))
	}
	if hits == 0 || misses == 0 {
		t.Fatal("missing actual hit/miss evidence", hits, misses)
	}
	// Preserve exact chronological events and genuine key identities (not data).
	// Hash the trace for reproducibility; timings vary by host.
	raw, e := json.Marshal(events)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile("/tmp/zs-resume/studies/3626/out/trace.json", raw, 0600); e != nil {
		t.Fatal(e)
	}
	t.Logf("events=%d sha=%x", len(events), sha256.Sum256(raw))
}
