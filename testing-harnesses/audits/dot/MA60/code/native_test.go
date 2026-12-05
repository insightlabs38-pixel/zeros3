package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA60NativePartitionSurvival(t *testing.T) {
	l := df24Lab(t)
	for i := 0; i < 7; i++ {
		plain := b5Text(60501, 148<<10)
		plain = b5Mutate(plain, 6201+uint64(i), 4+i)
		l.put(fmt.Sprintf("release/key-%02d", i), df3Gzip(t, plain, fmt.Sprintf("version-%d", i)))
	}
	l.reclaim()
	for _, mode := range []struct {
		name, prefix string
		stage, joint bool
	}{
		{"archive", "", false, false},
		{"staged-representations", "", true, false},
		{"release-only", "release/", false, false},
		{"joint-pack", "", false, true},
	} {
		t.Run(mode.name, func(t *testing.T) {
			p := df24Policy(OptimizePolicy{Profile: "archive", AuthPolicy: AuthPolicy{AllowRep: true}, SurvivorKeep: 2, SurvivorWeight: 0.2,
				StageReps: mode.stage, JointPlacement: mode.joint, MaxEvals: 2500})
			if mode.prefix != "" {
				p.Bucket, p.Prefix = "b", mode.prefix
			}
			g := df24Graph(t, l.s, df24NoCache(p))
			defer g.close()
			expected, ids := ma60PartitionOracle(g)
			initial := slices.Clone(g.survivorMask())
			em := ma60SurvivorOracle(g, initial)
			g.markSurvivors()
			if !reflect.DeepEqual(g.survives, em) {
				t.Fatal("native survivor mask disagreed with oracle")
			}
			g.partition()
			if !reflect.DeepEqual(g.parts, expected) || !reflect.DeepEqual(g.partOf, ids) {
				t.Fatal("native partition disagreed with oracle")
			}
			e, _ := g.solve("global", 0)
			for _, part := range g.parts {
				if !e.feasibleAll(part) {
					t.Fatal("native persistence plan is infeasible")
				}
			}
			// Hash full identities for selected records and all component dependency chains.
			var result []any
			reps := 0
			for i, n := range g.nodes {
				for _, op := range n.opts {
					if op.kind == rgRep {
						reps++
					}
				}
				o := n.opts[e.sel[i]]
				result = append(result, n.sha, o.sum, o.label, g.partOf[i], g.survives[i])
				for _, j := range o.comps {
					result = append(result, g.csha[j], g.clen[j], g.cphys[j])
				}
			}
			b, err := json.Marshal(result)
			mustOK(t, err)
			t.Logf("MA60NATIVE mode=%s nodes=%d partitions=%d reps=%d table=%x selected=%x bytes=%d", mode.name, len(g.nodes), len(g.parts), reps, df24Sig(g), sha256.Sum256(b), e.retainedBytes())
		})
	}
	l.exact("native graph audit did not change objects")
}

func TestMA60PrepareSmallNative(t *testing.T) {
	root := os.Getenv("MA60_NATIVE_SMALL")
	if root == "" {
		t.Skip("explicit benchmark store output required")
	}
	l := newAuthLab(t)
	for i := 0; i < 8192; i++ {
		data := genRandomBytes(int64(i+600006), 120)
		l.put(fmt.Sprintf("small/obj-%05d", i), data)
	}
	l.close()
	dst := filepath.Join(root, "small-8192")
	mustOK(t, os.MkdirAll(dst, 0700))
	mustOK(t, os.CopyFS(dst, os.DirFS(l.dir)))
}
func TestMA60NativePartTiming(t *testing.T) {
	root, fam := os.Getenv("MA60_NATIVE_FIXTURES"), os.Getenv("MA60_FAMILY")
	if root == "" || fam == "" {
		t.Skip("explicit native fixture path")
	}
	l := &authLab{t: t, dir: t.TempDir()}
	mustOK(t, os.CopyFS(l.dir, os.DirFS(filepath.Join(root, fam))))
	l.open()
	defer l.close()
	p := df24NoCache(df24Policy(OptimizePolicy{Profile: "mixed", Discovery: "region"})).norm()
	g, err := l.s.rgBuild(t.Context(), p)
	mustOK(t, err)
	mustOK(t, g.generate(t.Context()))
	defer g.close()
	g.partition()
	want, ids := ma60PartitionOracle(g)
	if !reflect.DeepEqual(g.parts, want) || !reflect.DeepEqual(g.partOf, ids) {
		t.Fatal("native partition mismatch")
	}
	wantB, err := json.Marshal([]any{want, ids})
	mustOK(t, err)
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	t0 := time.Now()
	const loops = 40
	for range loops {
		g.partition()
	}
	elapsed := time.Since(t0).Nanoseconds() / loops
	runtime.ReadMemStats(&b)
	last, err := json.Marshal([]any{g.parts, g.partOf})
	mustOK(t, err)
	if !bytes.Equal(wantB, last) {
		t.Fatal("layout changed between iterations")
	}
	t.Logf("MA60NATPART family=%s nodes=%d comps=%d partitions=%d loops=%d ns=%d B=%d allocs=%d sha=%x", fam, len(g.nodes), len(g.cphys), len(g.parts), loops, elapsed, (b.TotalAlloc-a.TotalAlloc)/loops, (b.Mallocs-a.Mallocs)/loops, sha256.Sum256(last))
}
