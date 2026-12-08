package main

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

type ma619Bucket struct {
	list    []resolvedRule
	exact   map[string]tier
	lengths []int
}
type ma619Scope struct {
	fallback tier
	b        map[string]*ma619Bucket
}
type ma619Index struct {
	scopes [numScopes]ma619Scope
	exact  bool
}

func ma619Build(stock tierResolver, exact bool) ma619Index {
	var x ma619Index
	x.exact = exact
	for scope := range numScopes {
		a := &x.scopes[scope]
		a.fallback = builtinScopeTiers[scope]
		seenGlobal := false
		for _, r := range stock.rules[scope] {
			if r.bucket == "" {
				if !seenGlobal {
					a.fallback = r.t
					seenGlobal = true
				}
				continue
			}
			if a.b == nil {
				a.b = map[string]*ma619Bucket{}
			}
			g := a.b[r.bucket]
			if g == nil {
				g = &ma619Bucket{}
				a.b[r.bucket] = g
			}
			if !exact {
				g.list = append(g.list, r)
				continue
			}
			if g.exact == nil {
				g.exact = map[string]tier{}
			}
			if _, ok := g.exact[r.prefix]; !ok {
				g.exact[r.prefix] = r.t
				g.lengths = append(g.lengths, len(r.prefix))
			}
		}
		for _, g := range a.b {
			if !exact {
				slices.SortStableFunc(g.list, func(a, b resolvedRule) int { return cmp.Compare(b.rank[1], a.rank[1]) })
				continue
			}
			slices.Sort(g.lengths)
			g.lengths = slices.Compact(g.lengths)
			slices.Reverse(g.lengths)
		}
	}
	return x
}
func (x *ma619Index) resolve(sc rootScope, bucket, key string) tier {
	a := &x.scopes[sc]
	r := a.b[bucket]
	if r == nil {
		return a.fallback
	}
	if x.exact {
		for _, n := range r.lengths {
			if n <= len(key) {
				if v, ok := r.exact[key[:n]]; ok {
					return v
				}
			}
		}
	} else {
		for _, r := range r.list {
			if strings.HasPrefix(key, r.prefix) {
				return r.t
			}
		}
	}
	return a.fallback
}

type ma619Query struct {
	scope       rootScope
	bucket, key string
}

func TestMA619PolicyResolverParity(t *testing.T) {
	var p tierPolicy
	add := func(sc rootScope, b, k string, tp tier) {
		p.rules = append(p.rules, tierPolicyRule{Scope: sc.String(), Bucket: b, Prefix: k, Tier: tp.String()})
	}
	for sc := range numScopes {
		add(sc, "", "", tierCold)
		add(sc, "x", "", tierWarm)
		add(sc, "x", "a", tierHot)
		add(sc, "x", "a/ü", tierCold)
		add(sc, "x", "a/ü/z", tierWarm)
		add(sc, "x", "a/一", tierHot)
		add(sc, "x", "a/ü/z", tierHot) // unresolved builder tie retains first
		add(sc, "xy", "b", tierWarm)
		add(sc, "y", "", tierCold)
	}
	stock := p.resolver()
	for _, mode := range []bool{false, true} {
		q := ma619Build(stock, mode)
		for sc := range numScopes {
			for _, bucket := range []string{"x", "xy", "xü", "y", "", "other"} {
				for _, key := range []string{"", "a", "b", "a\x00x", "a/ü", "a/ü/z", "a/一à", "aï", "a//", "abc"} {
					if got, want := q.resolve(sc, bucket, key), stock.resolve(sc, bucket, key); got != want {
						t.Fatalf("scope=%v b=%q key=%q got=%v want=%v", sc, bucket, key, got, want)
					}
				}
			}
		}
	}
}

func TestMA619NativeRootPolicyCosts(t *testing.T) {
	gold := os.Getenv("MA619_GOLD")
	if gold == "" {
		t.Skip("native rooted fixture required")
	}
	dir := t.TempDir()
	mustOK(t, os.CopyFS(dir, os.DirFS(filepath.Join(gold, "4096"))))
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	var roots []ma619Query
	rr, e := s.computeReachabilityObserved(false, func(sc rootScope, b, k string, _ []chunkRef) { roots = append(roots, ma619Query{sc, b, k}) })
	mustOK(t, e)
	if !rr.OK() || rr.CurrentRootCount != 4096 || rr.SnapshotRootCount != 4096 || rr.MultipartRootCount != 1 {
		t.Fatal("native root fixture differs")
	}
	controls := []ma619Query{
		{scopeCurrent, "b", "cold/k-00001"}, {scopeMultipart, "c", "hot/upload"}, {scopeCurrent, "tenant-0001", "prefix/001/物"}, {scopeHistory, "no-tenant", "/"},
	}
	queries := append(slices.Clone(roots), controls...)
	for _, shape := range []string{"ordinary", "wide", "dense"} {
		t.Run(shape, func(t *testing.T) {
			policy := tierPolicy{rules: []tierPolicyRule{{Scope: "current", Bucket: "b", Prefix: "warm/", Tier: "warm"}, {Scope: "current", Bucket: "b", Prefix: "cold/", Tier: "cold"}, {Scope: "snapshot", Bucket: "b", Tier: "cold"}}}
			if shape == "wide" {
				for i := range 1024 {
					for j := range 3 {
						policy.rules = append(policy.rules, tierPolicyRule{Scope: "current", Bucket: fmt.Sprintf("tenant-%04d", i), Prefix: fmt.Sprintf("prefix/%03d/", j), Tier: tierCold.String()})
					}
				}
			}
			if shape == "dense" {
				for i := range 1536 {
					policy.rules = append(policy.rules, tierPolicyRule{Scope: "current", Bucket: "b", Prefix: fmt.Sprintf("cold/k-%05d", i), Tier: tierWarm.String()})
				}
			}
			for _, r := range policy.rules {
				mustOK(t, r.validate())
			}
			policy.canonicalize()
			stock := policy.resolver()
			var want []tier
			for _, q := range queries {
				want = append(want, stock.resolve(q.scope, q.bucket, q.key))
			}
			order := []string{"base", "bucket", "length", "alias"}
			if os.Getenv("MA619_REVERSE") == "1" {
				slices.Reverse(order)
			}
			for _, kind := range order {
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := ma483CPU(t)
				var f func(rootScope, string, string) tier
				var x ma619Index
				if kind == "base" || kind == "alias" {
					f = stock.resolve
				} else {
					x = ma619Build(stock, kind == "length")
					f = x.resolve
				}
				build := ma483CPU(t) - start
				runtime.ReadMemStats(&b)
				buildB := b.TotalAlloc - a.TotalAlloc
				for i, q := range queries {
					if f(q.scope, q.bucket, q.key) != want[i] {
						t.Fatal("native root target differs")
					}
				}
				var expect uint64
				for _, k := range want {
					expect += uint64(k)
				}
				repeats := 8
				if shape == "ordinary" {
					repeats = 64
				}
				for k := range 7 {
					runtime.GC()
					runtime.ReadMemStats(&a)
					start := ma483CPU(t)
					var sum uint64
					for range repeats {
						for _, q := range queries {
							sum += uint64(f(q.scope, q.bucket, q.key))
						}
					}
					cpu := ma483CPU(t) - start
					runtime.ReadMemStats(&b)
					if sum != expect*uint64(repeats) {
						t.Fatal("measurement target sum not exact")
					}
					t.Logf("MA619 shape=%s arm=%s sample=%d rules=%d roots=%d repeats=%d cpuNS=%d allocB=%d indexCPU=%d indexB=%d", shape, kind, k, len(policy.rules), len(queries), repeats, cpu, b.TotalAlloc-a.TotalAlloc, build, buildB)
				}
			}
		})
	}
}
