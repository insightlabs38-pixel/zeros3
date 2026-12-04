package main

// F18 research tooling (not for integration): ZEROS3_F18_HOOK replaces optimize's candidate discovery with a
// same-key version chain, to isolate delta orientation (track B) from base discovery:
//
//	prev1 / prevN  the nearest earlier version(s) of the same key (forward, oldest-anchored chains)
//	next1 / nextN  the nearest later version(s) of the same key (reverse, newest-anchored chains)
//
//	plan           exactly the bases an earlier optimize chose (ZEROS3_F18_PLAN: "target-sha\tbase-prefix[,base-prefix]"
//	               lines from its report), as one single or one multi-base set; every other target gets none
//
// N is the policy's candidate count. Objects with no other version of their key get no candidates (CDC).

import (
	"bufio"
	"cmp"
	"encoding/hex"
	"os"
	"slices"
	"strings"
)

func f18PlanHook(path string) func(g *rgGraph, v int32) rgCandSet {
	plan := map[string][]string{}
	if f, err := os.Open(path); err == nil {
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			if t, b, ok := strings.Cut(sc.Text(), "\t"); ok {
				plan[t] = strings.Split(b, ",")
			}
		}
		f.Close()
	}
	return func(g *rgGraph, v int32) rgCandSet {
		t := g.nodes[v]
		want, ok := plan[hex.EncodeToString(t.sha[:])]
		if !ok || t.obj == nil {
			return rgCandSet{}
		}
		var set []int32
		for _, p := range want {
			for i, b := range g.nodes {
				if int32(i) != v && b.live && b.obj != nil && b.obj.bucket == t.obj.bucket && b.sk != nil &&
					strings.HasPrefix(hex.EncodeToString(b.sha[:]), p) {
					set = append(set, int32(i))
					break
				}
			}
		}
		if len(set) != len(want) {
			return rgCandSet{}
		}
		if len(set) == 1 {
			return rgCandSet{singles: set}
		}
		return rgCandSet{multi: [][]int32{set}}
	}
}

func f18Hook() func(g *rgGraph, v int32) rgCandSet {
	mode := os.Getenv("ZEROS3_F18_HOOK")
	if mode == "" {
		return nil
	}
	if mode == "plan" {
		return f18PlanHook(os.Getenv("ZEROS3_F18_PLAN"))
	}
	return func(g *rgGraph, v int32) rgCandSet {
		if g.nodes[v].obj == nil {
			return rgCandSet{}
		}
		older, newer := f18SameKey(g, v)
		n := max(1, g.pol.Candidates)
		var c []int32
		switch mode {
		case "prev1":
			c = older[:min(1, len(older))]
		case "next1":
			c = newer[:min(1, len(newer))]
		case "prevN":
			c = older[:min(n, len(older))]
		case "nextN":
			c = newer[:min(n, len(newer))]
		}
		return rgCandSet{singles: c}
	}
}

// f18SameKey lists the other live versions of v's key (same bucket, sketched, within xdMaxObject), each list nearest
// first: older ones (earlier archival time) and newer ones.
func f18SameKey(g *rgGraph, v int32) (older, newer []int32) {
	t := g.nodes[v]
	order := func(a, b int32) int { return cmp.Or(g.nodes[a].obj.t.Compare(g.nodes[b].obj.t), cmp.Compare(a, b)) }
	for i, b := range g.nodes {
		u := int32(i)
		if u == v || !(b.live || b.canon != nil) || b.obj == nil || b.obj.bucket != t.obj.bucket || b.obj.key != t.obj.key ||
			b.sk == nil || b.size > xdMaxObject {
			continue
		}
		if order(u, v) < 0 {
			older = append(older, u)
		} else {
			newer = append(newer, u)
		}
	}
	slices.SortFunc(older, func(a, b int32) int { return order(b, a) })
	slices.SortFunc(newer, order)
	return older, newer
}
