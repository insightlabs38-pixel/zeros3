package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestMA154RejectedSequence(t *testing.T) {
	root := os.Getenv("MA154_REAL_INPUTS")
	if root == "" {
		t.Skip("set MA154_REAL_INPUTS to the frozen LR92 challenge")
	}
	files, e := filepath.Glob(filepath.Join(root, "*.bin"))
	if e != nil || len(files) != 53 {
		t.Fatal("wrong fixture", len(files), e)
	}
	var body [][]byte
	for _, p := range files {
		b, e := os.ReadFile(p)
		if e != nil || lzrcWorthTrying(b) {
			t.Fatal("challenge not entirely rejected", p, e)
		}
		body = append(body, b)
	}
	base := new154()
	var want [][]byte
	var kinds []byte
	for _, b := range body {
		x, k := base.encode(b)
		want = append(want, bytes.Clone(x))
		kinds = append(kinds, k)
	}
	var modes []mode154
	for _, v := range variants154 {
		if v.name == "base" || v.name == "front" || v.name == "front-proof" {
			modes = append(modes, v)
		}
	}
	if len(modes) != 3 {
		t.Fatal(len(modes))
	}
	for rep := range 9 {
		for j := range modes {
			v := modes[(j+rep)%len(modes)]
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			t0 := time.Now()
			c := new154()
			total := 0
			for i, d := range body {
				out, k := v.f(c, d)
				if k != kinds[i] || !bytes.Equal(out, want[i]) {
					t.Fatal("real rejected sequence changed", v.name, i)
				}
				total += len(out)
			}
			d := time.Since(t0).Nanoseconds()
			runtime.ReadMemStats(&b)
			fmt.Printf("SEQ154\t%d\t%s\t%d\t%t\t%d\t%d\t%d\t%d\n", rep, v.name, len(body), c.lz != nil, cap(c.bbuf), d, b.TotalAlloc-a.TotalAlloc, total)
		}
	}
}
