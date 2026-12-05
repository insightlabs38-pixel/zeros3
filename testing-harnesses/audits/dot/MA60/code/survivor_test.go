package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func ma60SurvivorCase(n, families, fanout, keep int, seed uint64, prune bool) (*rgGraph, []bool) {
	r := rand.New(rand.NewPCG(seed, seed^0x36129992))
	g := &rgGraph{nodes: make([]*rgNode, n), survives: make([]bool, n)}
	g.pol.SurvivorKeep = keep
	for i := range g.nodes {
		nd := &rgNode{live: !prune || r.IntN(7) != 0, sha: sha256.Sum256([]byte(fmt.Sprint(seed, ":", i)))}
		bucket := fmt.Sprintf("bucket-%d", i/families%3)
		key := fmt.Sprintf("repo_%04d/v%d", i%families, i)
		if i%5 == 0 {
			key = fmt.Sprintf("unqualified-%d", i)
		}
		nd.obj = &authObj{bucket: bucket, key: key, t: time.Unix(int64(r.IntN(max(2, n/4))), 0)}
		g.nodes[i] = nd
		g.survives[i] = !prune || r.IntN(10) != 0
	}
	for i := range g.nodes {
		o := &rgOpt{kind: rgDelta}
		for j := 0; j < fanout; j++ {
			if i%3 != 0 && i+families*3 < n {
				b := i + families*3
				o.bases = append(o.bases, int32(b))
			} else if j != 0 && n > 0 && i%7 != 0 {
				o.bases = append(o.bases, int32(r.IntN(n)))
			}
		}
		g.nodes[i].opts = []*rgOpt{{kind: rgCDC}, o}
	}
	return g, slices.Clone(g.survives)
}

func ma60SurvivorOracle(g *rgGraph, prereq []bool) []bool {
	n := len(g.nodes)
	want := make([]bool, n)
	p := make([]string, n)
	k := g.pol.SurvivorKeep
	for i, nd := range g.nodes {
		want[i] = prereq[i] && nd.live
		if want[i] && nd.obj != nil {
			p[i] = nd.obj.bucket + "\x00" + nd.obj.key[:strings.LastIndexByte(nd.obj.key, '/')+1]
		}
	}
	if k <= 0 {
		return want
	}
	nbr := make([][]int, n)
	add := func(a, b int) { nbr[a] = append(nbr[a], b); nbr[b] = append(nbr[b], a) }
	linked := make([]bool, n)
	for i, nd := range g.nodes {
		if p[i] == "" {
			continue
		}
		for _, o := range nd.opts {
			for _, u := range o.bases {
				if p[i] == p[u] {
					linked[i], linked[u] = true, true
					add(i, int(u))
				}
			}
		}
	}
	unlinked := map[string][]int{}
	for i, pr := range p {
		if !linked[i] && pr != "" {
			unlinked[pr] = append(unlinked[pr], i)
		}
	}
	for _, s := range unlinked {
		for _, j := range s[1:] {
			add(s[0], j)
		}
	}
	seen := make([]bool, n)
	for i, ok := range want {
		if !ok || seen[i] {
			continue
		}
		a := []int{i}
		seen[i] = true
		for j := 0; j < len(a); j++ {
			for _, v := range nbr[a[j]] {
				if !seen[v] {
					seen[v] = true
					a = append(a, v)
				}
			}
		}
		// Pick independently by repeatedly selecting the most recent remaining candidate.
		for step := 0; step < min(k, len(a)); step++ {
			m := step
			for j := step + 1; j < len(a); j++ {
				x, y := g.nodes[a[j]], g.nodes[a[m]]
				if x.obj.t.After(y.obj.t) || x.obj.t.Equal(y.obj.t) && bytes.Compare(x.sha[:], y.sha[:]) < 0 {
					m = j
				}
			}
			a[m], a[step] = a[step], a[m]
		}
		for _, v := range a[min(k, len(a)):] {
			want[v] = false
		}
	}
	return want
}

func TestMA60SurvivorExact(t *testing.T) {
	for f := 1; f <= 6; f++ {
		for _, shape := range []struct {
			n, fanout int
			prune     bool
		}{
			{0, 0, false}, {12, 0, false}, {43, 2, true}, {127, 9, true}, {1024, 3, false}, {8192, 4, false},
		} {
			for _, k := range []int{0, 1, 2, 8, 16, 17, 64, 1024} {
				g, init := ma60SurvivorCase(shape.n, f, shape.fanout, k, uint64(300+f+shape.n*39), shape.prune)
				g.markSurvivors()
				if exp := ma60SurvivorOracle(g, init); !reflect.DeepEqual(g.survives, exp) {
					t.Fatalf("survivor disagreement n=%d famil=%d fanout=%d keep=%d", shape.n, f, shape.fanout, k)
				}
			}
		}
	}
}
func BenchmarkMA60Survivors(b *testing.B) {
	for _, x := range []struct{ n, fam, k int }{{512, 4, 1}, {8192, 8, 2}, {32768, 2, 1}, {32768, 4, 128}} {
		g, init := ma60SurvivorCase(x.n, x.fam, 7, x.k, 600003, false)
		b.Run(fmt.Sprintf("%d-%d-keep%d", x.n, x.fam, x.k), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				copy(g.survives, init)
				g.markSurvivors()
			}
		})
	}
}
