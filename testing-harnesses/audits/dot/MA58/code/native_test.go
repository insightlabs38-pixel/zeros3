package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

func ma58RankGraph(n int, ties bool) (*rgGraph, map[uint64][]int32, map[string][]int32) {
	g := &rgGraph{}
	g.pol.Candidates = 4
	g.pol.Order = "oldest"
	g.nodes = make([]*rgNode, n)
	index := make(map[uint64][]int32)
	byKey := make(map[string][]int32)
	for i := range n {
		var b [8]byte
		binary.LittleEndian.PutUint64(b[:], uint64(i)+19)
		h := sha256.Sum256(b[:])
		o := &authObj{bucket: "b", key: fmt.Sprintf("fixture-%d", i%21), t: time.Unix(int64(i%393), 0)}
		nd := &rgNode{sha: h, size: 1 << 17, obj: o, live: i%19 != 1}
		if !nd.live && i%4 == 1 {
			nd.canon = &repCanon{}
		}
		if i%37 == 11 {
			nd.obj = nil
		}
		nd.sk = append(nd.sk, 1)
		if !ties {
			for _, f := range []uint64{uint64(i%9 + 2), uint64(i%33 + 12), uint64(i%7 + 49)} {
				nd.sk = append(nd.sk, f)
			}
		}
		g.nodes[i] = nd
		for _, f := range nd.sk {
			index[f] = append(index[f], int32(i))
		}
		if nd.obj != nil {
			byKey[o.bucket+"\x00"+o.key] = append(byKey[o.bucket+"\x00"+o.key], int32(i))
		}
	}
	return g, index, byKey
}
func ma58RankOracle(g *rgGraph, v int32, index map[uint64][]int32, byKey map[string][]int32) []int32 {
	costs := make([]int, len(g.nodes))
	nd := g.nodes[v]
	for _, f := range nd.sk {
		for _, u := range index[f] {
			if u != v {
				costs[u] += 2
			}
		}
	}
	for _, u := range byKey[nd.obj.bucket+"\x00"+nd.obj.key] {
		if u != v && costs[u] > 0 {
			costs[u]++
		}
	}
	var out []int32
	for u, c := range costs {
		a := g.nodes[u]
		if c != 0 && (a.live || a.canon != nil) && a.obj != nil && g.canonOrderOK(v, int32(u)) {
			out = append(out, int32(u))
		}
	}
	slices.SortFunc(out, func(a, b int32) int {
		if costs[a] > costs[b] {
			return -1
		}
		if costs[a] < costs[b] {
			return 1
		}
		return bytes.Compare(g.nodes[a].sha[:], g.nodes[b].sha[:])
	})
	if k := g.pol.Candidates; k >= 0 && k < len(out) {
		out = out[:k]
	}
	return out
}
func TestMA58RankExact(t *testing.T) {
	h := sha256.New()
	rng := rand.New(rand.NewPCG(58, 153))
	for _, n := range []int{1, 47, 527, 8321} {
		for _, ties := range []bool{true, false} {
			g, idx, key := ma58RankGraph(n, ties)
			for _, cap := range []int{0, 1, 2, 4, 8, 9, 64} {
				g.pol.Candidates = cap
				for i := 0; i < 14; i++ {
					v := int32(rng.IntN(n))
					if g.nodes[v].obj == nil {
						v = 0
					}
					if i%2 == 0 {
						g.pol.Order = "oldest"
					} else {
						g.pol.Order = "newest"
					}
					got, want := g.rgCandidates(v, idx, key), ma58RankOracle(g, v, idx, key)
					if !slices.Equal(got, want) {
						t.Fatalf("size=%d cap=%d order=%s v=%d, got=%v want=%v", n, cap, g.pol.Order, v, got, want)
					}
					fmt.Fprintf(h, "%d %t %d %d %s %v\n", n, ties, cap, v, g.pol.Order, got)
				}
			}
		}
	}
	t.Logf("MA58RANK cases=784 receipt=%x", h.Sum(nil))
}
func ma58BuildFixture(t *testing.T) *authLab {
	l := newAuthLab(t)
	first := b5Text(581, 214<<10)
	for i := 0; i < 5; i++ {
		l.put("in-history", first)
		if i%2 == 0 {
			l.put(fmt.Sprintf("outside-alias-%d", i), first)
		}
		first = b5Mutate(first, 582+uint64(i), 8)
	}
	out := b5Text(589, 164<<10)
	for i := 0; i < 3; i++ {
		l.put("out-history", out)
		if i == 1 {
			l.put("in-second", out)
		}
		out = b5Mutate(out, 599+uint64(i), 4)
	}
	for i := 0; i < 12; i++ {
		l.put(fmt.Sprintf("q-other-%d", i), b5Text(uint64(5_800+i), 16<<10))
	}
	l.reclaim()
	p := df24Policy(OptimizePolicy{Profile: "archive"})
	p.Apply = true
	r, err := l.s.AuthorityOptimize(t.Context(), p)
	mustOK(t, err)
	if len(r.Changes) == 0 {
		t.Fatal("fixture created no represented history")
	}
	return l
}
func TestMA58BuildExact(t *testing.T) {
	l := ma58BuildFixture(t)
	type hist struct {
		stamp    time.Time
		latest   [32]byte
		contents map[[32]byte]bool
	}
	h := sha256.New()
	for _, which := range []string{"full-newest", "full-oldest", "prefix", "multi-prefix"} {
		p := df24Policy(OptimizePolicy{})
		p.Order = "newest"
		in := func(s string) bool { return true }
		switch which {
		case "full-oldest":
			p.Order = "oldest"
		case "prefix":
			p.Bucket, p.Prefix = "b", "in-"
			in = func(s string) bool { return strings.HasPrefix(s, "in-") }
		case "multi-prefix":
			p.scopes = []optScope{{Bucket: "b", Prefix: "in-"}, {Bucket: "b", Prefix: "q-other-1"}}
			in = func(s string) bool { return strings.HasPrefix(s, "in-") || strings.HasPrefix(s, "q-other-1") }
		}
		g, err := l.s.rgBuild(t.Context(), p.norm())
		mustOK(t, err)
		history := map[string]*hist{}
		mustOK(t, l.s.eachLiveManifest(nil, func(m liveMan) error {
			if !in(m.key) {
				return nil
			}
			s, e := decodeHexSHA256(m.man.ObjectSHA256)
			if e != nil || m.man.TotalLength < 1 {
				return nil
			}
			k := m.bucket + "\x00" + m.key
			a := history[k]
			if a == nil {
				a = &hist{m.man.CreatedAt, s, map[[32]byte]bool{}}
				history[k] = a
			}
			a.contents[s] = true
			if m.man.CreatedAt.After(a.stamp) {
				a.stamp, a.latest = m.man.CreatedAt, s
			}
			return nil
		}))
		wants, wantn := map[[32]byte]bool{}, map[[32]byte]bool{}
		for _, v := range history {
			wants[v.latest] = true
			if len(v.contents) > 1 && p.Order == "newest" {
				wantn[v.latest] = true
			}
		}
		fmt.Fprintf(h, "%s n=%d ext=%v\n", which, len(g.nodes), g.ext)
		for i, nd := range g.nodes {
			sv := i < len(g.survives) && g.survives[i]
			if sv != wants[nd.sha] || nd.newest != wantn[nd.sha] {
				t.Fatalf("history or survival changed in %s", which)
			}
			if x, ok := g.idx[nd.sha]; !ok || x != int32(i) {
				t.Fatal("graph ordinal mismatch")
			}
			fmt.Fprintf(h, "%x %d %t %t %t %d %d %t\n", nd.sha, nd.size, sv, nd.newest, nd.fixed, nd.extDep, len(nd.opts), nd.cur != nil)
			for _, o := range nd.opts {
				fmt.Fprintf(h, "%d %v %v %v %v %d %d\n", o.kind, o.bases, o.pieces, o.comps, o.units, o.meta, o.write)
			}
		}
		g.close()
	}
	t.Logf("MA58BUILD representative scopes=4 receipt=%x", h.Sum(nil))
}

var ma58Sinks []int32
var ma58GraphSink *rgGraph

func BenchmarkMA58Rank(b *testing.B) {
	for _, n := range []int{47, 2048, 32768} {
		for _, ties := range []bool{true, false} {
			b.Run(fmt.Sprintf("%d/%t", n, ties), func(b *testing.B) {
				g, idx, key := ma58RankGraph(n, ties)
				b.ReportAllocs()
				for b.Loop() {
					ma58Sinks = g.rgCandidates(0, idx, key)
				}
			})
		}
	}
}
func BenchmarkMA58Build(b *testing.B) {
	dir := os.Getenv("MA58_NATIVE_STORE")
	if dir == "" {
		b.Skip("generated native fixture required")
	}
	s, e := OpenStore(dir)
	if e != nil {
		b.Fatal(e)
	}
	defer s.Close()
	for _, prefix := range []string{"", "text-wide-01"} {
		name := prefix
		if name == "" {
			name = "all"
		}
		b.Run(name, func(b *testing.B) {
			p := df24Policy(OptimizePolicy{Profile: "mixed"})
			p.Order = "newest"
			p.Prefix = prefix
			b.ReportAllocs()
			for b.Loop() {
				g, e := s.rgBuild(b.Context(), p.norm())
				if e != nil {
					b.Fatal(e)
				}
				ma58GraphSink = g
				g.close()
			}
		})
	}
}
