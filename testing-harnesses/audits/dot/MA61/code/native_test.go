package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestMA61NativeSelection(t *testing.T) {
	l := df32Lab(t)
	for _, lane := range []struct{ name, scope string }{
		{"edmonds", ""}, {"oracle", "fam0/"}, {"local", "fam1/"}, {"edmonds", "fam2/"},
	} {
		t.Run(lane.name+"-"+lane.scope, func(t *testing.T) {
			p := df24Policy(OptimizePolicy{Profile: "archive", Algorithm: lane.name})
			if lane.name == "oracle" {
				p.MaxTargets = 2
			}
			if lane.scope != "" {
				p.Bucket, p.Prefix = "b", lane.scope
			}
			g := df24Graph(t, l.s, df24NoCache(p))
			g.partition()
			e, oracled := g.solve(lane.name, 0)
			if lane.name == "oracle" && oracled == 0 {
				t.Fatal("native oracle control did not reach exact enumeration")
			}
			var desc []any
			for i, node := range g.nodes {
				o := node.opts[e.sel[i]]
				desc = append(desc, node.sha, o.sum, o.kind, o.label)
				for _, c := range o.comps {
					desc = append(desc, g.csha[c], g.clen[c], g.cphys[c])
				}
			}
			for _, part := range g.parts {
				if !e.feasibleAll(part) {
					t.Fatal("infeasible native plan")
				}
			}
			b, err := json.Marshal(desc)
			mustOK(t, err)
			g.close()
			t.Logf("MA61NATIVE lane=%s scope=%q nodes=%d oracled=%d bytes=%d option_table=%x selection=%x", lane.name, lane.scope, len(g.nodes), oracled, e.retainedBytes(), df24Sig(g), sha256.Sum256(b))
		})
	}
	p := df24Policy(OptimizePolicy{Profile: "archive", Algorithm: "edmonds"})
	p.Apply = true
	r, e := l.s.AuthorityOptimize(t.Context(), p)
	mustOK(t, e)
	l.exact("after root solver apply")
	l.verifyOK("after root solver apply")
	l.close()
	l.open()
	l.exact("after root solver restart")
	l.verifyOK("after root solver restart")
	if r.Applied == 0 || r.Failed != 0 {
		t.Fatalf("native apply control did not exercise successful transitions: applied=%d failed=%d", r.Applied, r.Failed)
	}
	files, e := l.s.authFiles()
	mustOK(t, e)
	slices.SortFunc(files, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
	h := sha256.New()
	for _, sum := range files {
		rec, e := l.s.authLoad(sum)
		mustOK(t, e)
		if rec != nil {
			fmt.Fprintf(h, "%x %v %v %v %v\n", sum, rec.Form, rec.Pieces, rec.Bases, rec.Root)
		}
	}
	t.Logf("MA61NATIVE applied=%d published=%x", r.Applied, h.Sum(nil))
}
func TestMA61NativeCycles(t *testing.T) {
	from, fam := os.Getenv("MA61_FIXTURES"), os.Getenv("MA61_FAMILY")
	if from == "" || fam == "" {
		t.Skip("explicit contraction fixture needed")
	}
	l := &authLab{t: t, dir: t.TempDir()}
	mustOK(t, os.CopyFS(l.dir, os.DirFS(filepath.Join(from, fam))))
	l.open()
	defer l.close()
	p := df24Policy(OptimizePolicy{Profile: "archive", Algorithm: "edmonds", Discovery: "region"})
	g := df24Graph(t, l.s, df24NoCache(p))
	defer g.close()
	g.partition()
	done := ma61CycleCounter()
	e, _ := g.solve("edmonds", 0)
	stats := done()
	for _, part := range g.parts {
		if !e.feasibleAll(part) {
			t.Fatal("retained invalid native plan")
		}
	}
	t.Logf("MA61CYCLES family=%s nodes=%d partitions=%d bytes=%d invocations=%d contracted=%d largest_vertices=%d largest_edges=%d max_depth=%d", fam, len(g.nodes), len(g.parts), e.retainedBytes(), stats[0], stats[1], stats[2], stats[3], stats[4])
}
