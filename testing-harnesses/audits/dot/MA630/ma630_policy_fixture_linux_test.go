package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func ma630Key(shape string, i int) string {
	const stem = "schema/schema/"
	switch shape {
	case "wrong-stem":
		return "unrelated/" + strings.Repeat("x", 850) + fmt.Sprintf("%04x", i)
	case "near-miss":
		return stem + strings.Repeat("a", 850) + fmt.Sprintf("%04x", i)
	case "mixed-long":
		if i%3 == 0 {
			return stem + strings.Repeat("a", 1+i%512) + "!" + fmt.Sprintf("%04x", i)
		}
		if i%3 == 1 {
			return "unrelated/" + strings.Repeat("x", 850) + fmt.Sprintf("%04x", i)
		}
		return stem + strings.Repeat("a", 850) + fmt.Sprintf("%04x", i)
	default:
		panic(shape)
	}
}

func ma630Policy(shape string) tierPolicy {
	p := tierPolicy{rules: []tierPolicyRule{{Scope: "current", Tier: "warm"}, {Scope: "current", Bucket: "b", Tier: "cold"}}}
	for i := range 512 {
		r := tierPolicyRule{Scope: "current", Bucket: "b", Prefix: "schema/schema/" + strings.Repeat("a", i+1) + "!", Tier: [...]string{"cold", "warm", "hot"}[i%3]}
		if shape == "near-miss" && i%9 == 0 {
			// The terminal byte agrees with some unrelated prefixes.
			r.Prefix = "schema/schema/" + strings.Repeat("a", i/2) + "zig" + strings.Repeat("a", i-i/2)
		}
		p.rules = append(p.rules, r)
	}
	return p
}

func TestMA630CreateLongPolicySeeds(t *testing.T) {
	root := os.Getenv("MA630_CREATE")
	if root == "" {
		t.Skip("explicit scratch destination required")
	}
	useLooseLayout(t, "object-key policy attribution unconfounded by packed segment inventory")
	for _, shape := range []string{"wrong-stem", "near-miss", "mixed-long"} {
		t.Run(shape, func(t *testing.T) {
			dir := filepath.Join(root, shape)
			mustOK(t, os.MkdirAll(dir, 0755))
			s, e := OpenStore(dir)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			for i := range 2048 {
				mustPutObject(t, s, "b", ma630Key(shape, i), genRandomBytes(int64(630000+i), 128), "application/octet-stream", nil)
			}
			mustOK(t, s.Close())
			p := ma630Policy(shape)
			for _, r := range p.rules {
				mustOK(t, r.validate())
			}
			mustOK(t, saveTierPolicy(dir, p))
			_, e = loadTierPolicy(dir)
			mustOK(t, e)
		})
	}
}

func TestMA630NativeLongPolicyCompare(t *testing.T) {
	root := os.Getenv("MA630_SEED")
	if root == "" {
		t.Skip("explicit shared seed required")
	}
	order := []string{"wrong-stem", "near-miss", "mixed-long"}
	if os.Getenv("MA627_REVERSE") == "1" {
		slices.Reverse(order)
	}
	for _, shape := range order {
		t.Run(shape, func(t *testing.T) {
			dir := t.TempDir()
			mustOK(t, os.CopyFS(dir, os.DirFS(filepath.Join(root, shape))))
			opt := rebalanceOptions{TargetBytes: defaultPackTargetBytes}
			r, e := tierRebalance(dir, opt)
			mustOK(t, e)
			if !r.LiveSetOK || r.PolicyRules != 514 || r.RootCounts["current"] != 2048 {
				t.Fatalf("control is not the frozen native fixture: roots=%v count=%d", r.RootCounts, r.PolicyRules)
			}
			if shape == "mixed-long" && (r.ChunksByTarget["hot"] == 0 || r.ChunksByTarget["warm"] == 0 || r.ChunksByTarget["cold"] == 0) {
				t.Fatalf("true nested matches missing: %v", r.ChunksByTarget)
			}
			raw, e := json.Marshal(r)
			mustOK(t, e)
			exp := sha256.Sum256(raw)
			for sample := range 7 {
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				cpu, wall := ma483CPU(t), time.Now()
				for range 2 {
					q, e := tierRebalance(dir, opt)
					mustOK(t, e)
					body, e := json.Marshal(q)
					mustOK(t, e)
					if sha256.Sum256(body) != exp {
						t.Fatal("report changed within one mirror")
					}
				}
				cost, elapsed := ma483CPU(t)-cpu, time.Since(wall)
				runtime.ReadMemStats(&b)
				t.Logf("MA630 shape=%s sample=%d cpuNS=%d wallNS=%d allocB=%d report=%x", shape, sample, cost, elapsed, b.TotalAlloc-a.TotalAlloc, exp)
			}
		})
	}
}
