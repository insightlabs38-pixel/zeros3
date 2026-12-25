package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

type r317score struct {
	u int32
	n int
}
type r317scratch struct {
	score   []int
	touched []int32
	all     []r317score
}

func (s *r317scratch) rank(g *rgGraph, v int32, inv map[uint64][]int32, byKey map[string][]int32) []int32 {
	nd := g.nodes[v]
	for _, f := range nd.sk {
		for _, u := range inv[f] {
			if u != v {
				if s.score[u] == 0 {
					s.touched = append(s.touched, u)
				}
				s.score[u] += 2
			}
		}
	}
	for _, u := range byKey[nd.obj.bucket+"\x00"+nd.obj.key] {
		if u != v && s.score[u] > 0 {
			s.score[u]++
		}
	}
	for _, u := range s.touched {
		n := s.score[u]
		s.score[u] = 0
		un := g.nodes[u]
		if (un.live || un.canon != nil) && un.obj != nil && g.canonOrderOK(v, u) {
			s.all = append(s.all, r317score{u, n})
		}
	}
	s.touched = s.touched[:0]
	slices.SortFunc(s.all, func(a, b r317score) int {
		return cmp.Or(cmp.Compare(b.n, a.n), bytes.Compare(g.nodes[a.u].sha[:], g.nodes[b.u].sha[:]))
	})
	var out []int32
	for _, c := range s.all {
		if len(out) == g.pol.Candidates {
			break
		}
		out = append(out, c.u)
	}
	s.all = s.all[:0]
	return out
}
func r317Panel(t *testing.T, name string, roots []string) {
	g := &rgGraph{pol: OptimizePolicy{AuthPolicy: AuthPolicy{Candidates: 8}}}
	inv := map[uint64][]int32{}
	byKey := map[string][]int32{}
	seen := map[[32]byte]bool{}
	h := sha256.New()
	for _, root := range roots {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.IsDir() {
				return nil
			}
			ext := filepath.Ext(path)
			if ext != ".yaml" && ext != ".json" && ext != ".js" {
				return nil
			}
			b, e := os.ReadFile(path)
			if e != nil {
				return e
			}
			if len(b) < 64 {
				return nil
			}
			sha := sha256.Sum256(b)
			if seen[sha] {
				return nil
			}
			seen[sha] = true
			rel, e := filepath.Rel(root, path)
			if e != nil {
				return e
			}
			_, key, ok := strings.Cut(rel, string(os.PathSeparator))
			if !ok {
				key = rel
			}
			obj := &authObj{bucket: filepath.Base(root), key: key}
			nd := &rgNode{sha: sha, size: int64(len(b)), obj: obj, live: true, sk: authFeatures(b, 16)}
			v := int32(len(g.nodes))
			g.nodes = append(g.nodes, nd)
			h.Write(sha[:])
			for _, f := range nd.sk {
				inv[f] = append(inv[f], v)
			}
			k := obj.bucket + "\x00" + obj.key
			byKey[k] = append(byKey[k], v)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(g.nodes) < 10 {
		t.Fatal("insufficient actual objects", len(g.nodes))
	}
	scratch := &r317scratch{score: make([]int, len(g.nodes))}
	var expected [][]int32
	var fanout []int
	totalPosts := 0
	empty := 0
	for v, nd := range g.nodes {
		w := g.rgCandidates(int32(v), inv, byKey)
		got := scratch.rank(g, int32(v), inv, byKey)
		if !slices.Equal(w, got) {
			t.Fatalf("real candidate mismatch at %d", v)
		}
		expected = append(expected, w)
		fanout = append(fanout, len(g.score))
		if len(w) == 0 {
			empty++
		}
		for _, f := range nd.sk {
			totalPosts += len(inv[f])
		}
	}
	slices.Sort(fanout)
	t.Logf("family=%s objects=%d fixture=%x postings=%d score_fanout_p50=%d p95=%d max=%d empty=%d array_bytes=%d touched_cap=%d ranked_cap=%d", name, len(g.nodes), h.Sum(nil), totalPosts, fanout[len(fanout)/2], fanout[len(fanout)*95/100], fanout[len(fanout)-1], empty, len(scratch.score)*8, cap(scratch.touched), cap(scratch.all))
	// Alternate arms, include results and exact check but not feature construction.
	for round := 0; round < 3; round++ {
		for arm := 0; arm < 2; arm++ {
			useScratch := (arm+round)%2 == 1
			runtime.GC()
			var a, z runtime.MemStats
			runtime.ReadMemStats(&a)
			at := time.Now()
			var checksum int
			for repeat := 0; repeat < 16; repeat++ {
				for v := range g.nodes {
					var got []int32
					if useScratch {
						got = scratch.rank(g, int32(v), inv, byKey)
					} else {
						got = g.rgCandidates(int32(v), inv, byKey)
					}
					if !slices.Equal(got, expected[v]) {
						t.Fatal("repeat mismatch", v)
					}
					checksum += len(got)
				}
			}
			elapsed := time.Since(at)
			runtime.ReadMemStats(&z)
			t.Logf("family=%s round=%d scratch=%t elapsed=%s alloc=%d mallocs=%d checksum=%d", name, round, useScratch, elapsed, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, checksum)
		}
	}
	// Sparse eligibility and stale score controls on the same authentic feature graph.
	for v := range g.nodes {
		if v%7 == 0 {
			g.nodes[v].live = false
		}
	}
	for _, k := range []int{0, 1, 4, 64} {
		g.pol.Candidates = k
		for v := range g.nodes {
			if !slices.Equal(g.rgCandidates(int32(v), inv, byKey), scratch.rank(g, int32(v), inv, byKey)) {
				t.Fatal("ineligible/rank control", k, v)
			}
		}
	}
}
func TestBacklogRank317(t *testing.T) {
	r := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, f := range []struct {
		name  string
		roots []string
	}{
		{"certmgr", []string{"ref64-structured/certmgr-crd"}},
		{"prometheus", []string{"ref64-structured/promop-crd"}},
		{"formatjs", []string{"ref64-structured/formatjs-locale"}},
		{"cldr", []string{"ref64-structured/cldr-dates", "ref72-structured/cldr-numbers"}},
		{"mixed", []string{"ref64-structured/certmgr-crd", "ref64-structured/promop-crd", "ref64-structured/formatjs-locale", "ref72-structured/gateway-crd"}},
	} {
		t.Run(f.name, func(t *testing.T) {
			var paths []string
			for _, p := range f.roots {
				paths = append(paths, filepath.Join(r, p))
			}
			r317Panel(t, f.name, paths)
		})
	}
	fmt.Println("Scope: exact graph candidate rank kernel on real native sketch features; no claim of end-to-end optimizer speed.")
}
