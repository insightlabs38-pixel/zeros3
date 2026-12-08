package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func ma620Policy(shape string) tierPolicy {
	p := tierPolicy{rules: []tierPolicyRule{{Scope: "current", Bucket: "b", Prefix: "cold/", Tier: "cold"}, {Scope: "current", Bucket: "b", Prefix: "warm/", Tier: "warm"}, {Scope: "snapshot", Bucket: "b", Tier: "cold"}}}
	if shape == "wide" {
		for i := range 1024 {
			for j := range 3 {
				p.rules = append(p.rules, tierPolicyRule{Scope: "current", Bucket: fmt.Sprintf("tenant-%04d", i), Prefix: fmt.Sprintf("prefix/%03d/", j), Tier: tierCold.String()})
			}
		}
	}
	if shape == "dense" {
		for i := range 1536 {
			p.rules = append(p.rules, tierPolicyRule{Scope: "current", Bucket: "b", Prefix: fmt.Sprintf("cold/k-%05d", i), Tier: tierWarm.String()})
		}
	}
	return p
}
func TestMA620FullDryRunPaired(t *testing.T) {
	gold := os.Getenv("MA620_GOLD")
	if gold == "" {
		t.Skip("native paired root fixture required")
	}
	g1CDCSpecific(t, "cdcbaseline")
	order := []string{"ordinary", "wide", "dense"}
	if os.Getenv("MA620_REVERSE") == "1" {
		order = []string{"dense", "wide", "ordinary"}
	}
	for _, shape := range order {
		t.Run(shape, func(t *testing.T) {
			dir := t.TempDir()
			mustOK(t, os.CopyFS(dir, os.DirFS(filepath.Join(gold, "4096"))))
			p := ma620Policy(shape)
			for _, r := range p.rules {
				mustOK(t, r.validate())
			}
			mustOK(t, saveTierPolicy(dir, p))
			opts := rebalanceOptions{TargetBytes: defaultPackTargetBytes}
			stock, e := tierRebalance(dir, opts)
			mustOK(t, e)
			if !stock.DryRun || !stock.LiveSetOK || stock.RootCounts["current"] != 4096 || stock.RootCounts["snapshot"] != 4096 || stock.RootCounts["multipart"] != 1 {
				t.Fatal("not the intended live offline tier report")
			}
			data, e := json.Marshal(stock)
			mustOK(t, e)
			expected := sha256.Sum256(data)
			for sample := range 9 {
				runtime.GC()
				const reps = 2
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				cpu, wall := ma483CPU(t), time.Now()
				for range reps {
					got, e := tierRebalance(dir, opts)
					mustOK(t, e)
					enc, e := json.Marshal(got)
					mustOK(t, e)
					if sha256.Sum256(enc) != expected {
						t.Fatal("full offline report changed inside a measurement")
					}
				}
				cost, elapsed := ma483CPU(t)-cpu, time.Since(wall)
				runtime.ReadMemStats(&b)
				t.Logf("MA620 shape=%s rules=%d sample=%d reps=%d cpuNS=%d wallNS=%d allocB=%d report=%x", shape, len(p.rules), sample, reps, cost, elapsed, b.TotalAlloc-a.TotalAlloc, expected)
			}
		})
	}
}
