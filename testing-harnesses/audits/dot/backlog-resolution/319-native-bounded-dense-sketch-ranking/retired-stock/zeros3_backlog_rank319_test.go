package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func r319Oracle(g *rgGraph, v int32, inv map[uint64][]int32, byKey map[string][]int32) []int32 {
	nd := g.nodes[v]
	m := map[int32]int{}
	for _, f := range nd.sk {
		for _, u := range inv[f] {
			if u != v {
				m[u] += 2
			}
		}
	}
	for _, u := range byKey[nd.obj.bucket+"\x00"+nd.obj.key] {
		if u != v && m[u] > 0 {
			m[u]++
		}
	}
	var all []int32
	for u := range m {
		un := g.nodes[u]
		if (un.live || un.canon != nil) && un.obj != nil && g.canonOrderOK(v, u) {
			all = append(all, u)
		}
	}
	slices.SortFunc(all, func(a, b int32) int {
		return cmp.Or(cmp.Compare(m[b], m[a]), bytes.Compare(g.nodes[a].sha[:], g.nodes[b].sha[:]))
	})
	return all[:min(len(all), g.pol.Candidates)]
}

func TestBacklogRank319Exact(t *testing.T) {
	for _, n := range []int{32, 255, 256, 513, 2048, 65537} {
		g := &rgGraph{pol: OptimizePolicy{AuthPolicy: AuthPolicy{Candidates: 8, Order: "oldest"}}}
		for i := 0; i < n; i++ {
			var tag [8]byte
			binary.LittleEndian.PutUint64(tag[:], uint64(i))
			g.nodes = append(g.nodes, &rgNode{sha: sha256.Sum256(tag[:]), live: i%7 != 0, obj: &authObj{bucket: "b", key: fmt.Sprint(i % 5), t: time.Unix(int64(i), 0)}})
		}
		r := rand.New(rand.NewPCG(319, uint64(n)))
		inv := map[uint64][]int32{}
		byKey := map[string][]int32{}
		for i, nd := range g.nodes {
			for j := 0; j < 16; j++ {
				f := uint64(r.IntN(32))
				nd.sk = append(nd.sk, f)
				inv[f] = append(inv[f], int32(i))
			}
			k := nd.obj.bucket + "\x00" + nd.obj.key
			byKey[k] = append(byKey[k], int32(i))
		}
		// Alternate dense, sparse and duplicate-posting shapes on unchanged graph ownership.
		for round := 0; round < 48; round++ {
			v := int32(r.IntN(n))
			if round%3 == 0 {
				g.nodes[v].sk = append(g.nodes[v].sk[:0], uint64(100+round))
			}
			g.pol.Candidates = []int{0, 1, 8, 32}[round%4]
			want := r319Oracle(g, v, inv, byKey)
			got := g.rgCandidates(v, inv, byKey)
			if !slices.Equal(want, got) {
				t.Fatalf("n=%d round=%d got=%v want=%v", n, round, got, want)
			}
			clone := slices.Clone(got)
			other := int32((int(v) + 1) % n)
			_ = g.rgCandidates(other, inv, byKey)
			if !slices.Equal(got, clone) {
				t.Fatal("escaped result aliases scratch")
			}
		}
	}
}

var rank319DenseState func(*rgGraph) bool

func TestBacklogRank319Retired(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	base := filepath.Join(root, "ref72-structured/cldr-numbers")
	for _, count := range []int{288} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			var bodies [][]byte
			seen := map[[32]byte]bool{}
			e := filepath.WalkDir(base, func(p string, d fs.DirEntry, e error) error {
				if e != nil {
					return e
				}
				if d.IsDir() || len(bodies) >= count || filepath.Ext(p) != ".json" {
					return nil
				}
				b, e := os.ReadFile(p)
				if e != nil {
					return e
				}
				if len(b) < 4096 || len(b) > 8192 {
					return nil
				}
				h := sha256.Sum256(b)
				if !seen[h] {
					seen[h] = true
					bodies = append(bodies, b)
				}
				return nil
			})
			if e != nil || len(bodies) != count {
				t.Fatal("actual inputs", len(bodies), e)
			}
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			for i, b := range bodies {
				if _, e = seal199Put(s, "b", fmt.Sprintf("v/%04d", i), b, "application/json", nil); e != nil {
					t.Fatal(e)
				}
			}
			original := map[[32]byte]bool{}
			for i := range bodies {
				_, ent, e := s.ListVersions("b", fmt.Sprintf("v/%04d", i))
				if e != nil || ent == nil {
					t.Fatal("native source record", e)
				}
				m, _, e := s.readManifestSHA(ent.manifestUUID, ent.manifestSHA256)
				if e != nil {
					t.Fatal(e)
				}
				for _, c := range m.Chunks {
					k, e := decodeHexSHA256(c.SHA256)
					if e != nil {
						t.Fatal(e)
					}
					original[k] = true
				}
			}
			ranked := map[[32]byte][][32]byte{}
			calls, denseCalls := 0, 0
			pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, AllowDelta: true, Order: "oldest", MaxDepth: 2, MaxBases: 1, Candidates: 2, Workers: 2, MinObject: 1, ReserveFreeBytes: 128 << 20}, Profile: "archive", Algorithm: "global", Discovery: "sketch", observeDiscovery: func(g *rgGraph, v int32, found rgCandSet) {
				calls++
				if rank319DenseState != nil && rank319DenseState(g) {
					denseCalls++
				}
				row := make([][32]byte, 0, len(found.singles))
				for _, u := range found.singles {
					row = append(row, g.nodes[u].sha)
				}
				ranked[g.nodes[v].sha] = row
			}}
			var before, after runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&before)
			at := time.Now()
			r, e := s.AuthorityOptimize(t.Context(), pol)
			elapsed := time.Since(at)
			runtime.ReadMemStats(&after)
			if e != nil || r.Failed != 0 || calls != count || r.Applied == 0 {
				t.Fatal("native exact plan", e, r.Failed, calls, r.Applied)
			}
			keys := make([][32]byte, 0, len(ranked))
			for k := range ranked {
				keys = append(keys, k)
			}
			slices.SortFunc(keys, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
			h := sha256.New()
			for _, k := range keys {
				h.Write(k[:])
				h.Write([]byte{byte(len(ranked[k]))})
				for _, v := range ranked[k] {
					h.Write(v[:])
				}
			}
			hc := sha256.New()
			changes := slices.Clone(r.Changes)
			slices.SortFunc(changes, func(a, b OptimizeChange) int { return cmp.Compare(a.SHA, b.SHA) })
			for _, c := range changes {
				fmt.Fprintf(hc, "%s:%s:%s:%v:%d\n", c.SHA, c.From, c.To, c.Bases, c.Depth)
			}
			t.Logf("count=%d ranked=%x changes=%x calls=%d dense_state_calls=%d nodes=%d options=%d components=%d applied=%d planned=%d logical=%d meta=%d writes=%d rank_seconds=%.9f wall=%s alloc=%d", count, h.Sum(nil), hc.Sum(nil), calls, denseCalls, r.Nodes, r.Options, r.Components, r.Applied, r.Planned.ComponentBytes, r.Planned.LogicalBytes, r.Planned.MetaBytes, r.Planned.WriteBytes, r.Discovery.RankSeconds, elapsed, after.TotalAlloc-before.TotalAlloc)
			if _, e = s.placeAuthorityArchive(t.Context(), 0, true, 0, 0, 0); e != nil {
				t.Fatal("native retirement", e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			missing := 0
			for k := range original {
				if _, e := s.casStat(k); e != nil {
					missing++
				}
			}
			if missing == 0 {
				t.Fatal("no native CDC content physically retired")
			}
			ranked = map[[32]byte][][32]byte{}
			calls, denseCalls = 0, 0
			pol.Apply = false
			r2, e := s.AuthorityOptimize(t.Context(), pol)
			if e != nil || r2.Failed != 0 || calls != count {
				t.Fatal("retired native analysis", e, r2.Failed, calls)
			}
			keys = keys[:0]
			for k := range ranked {
				keys = append(keys, k)
			}
			slices.SortFunc(keys, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
			h.Reset()
			for _, k := range keys {
				h.Write(k[:])
				h.Write([]byte{byte(len(ranked[k]))})
				for _, u := range ranked[k] {
					h.Write(u[:])
				}
			}
			t.Logf("retired=%d original=%d ranked=%x calls=%d dense_state_calls=%d plan=%d logical=%d meta=%d", missing, len(original), h.Sum(nil), calls, denseCalls, r2.Planned.ComponentBytes, r2.Planned.LogicalBytes, r2.Planned.MetaBytes)
			for i, b := range bodies {
				ent, m, e := s.headServed("b", fmt.Sprintf("v/%04d", i))
				if e != nil || ent.size != int64(len(b)) {
					t.Fatal("root", i, e)
				}
				got, e := s.readServedRange(m, 0, ent.size)
				if e != nil || !bytes.Equal(got, b) {
					t.Fatal("exact restored", i, e)
				}
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("native deep", e, v.Issues)
			}
		})
	}
}
