package main

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"
)

type matrix194 struct {
	Name               string
	Original, Expanded int
	Sizes              []int64
	Candidates         [][]int
	Overhead           []int64
	Nets               []int64
	Len                []int
	WholeNS            []int64
	MinimaNS           int64
}

func TestLR94PriceMatrix(t *testing.T) {
	for _, x := range fixtureList156(t) {
		read := func(k [32]byte) ([]byte, error) { return x.source[k], nil }
		current := instrument156(x.list, read, nativeDictMaxBytes, false)
		expanded := instrument156(x.list, read, nativeDictMaxBytes, true)
		if len(expanded.cands) == 0 {
			continue
		}
		out := matrix194{
			Name:     x.name,
			Expanded: expanded.best, Nets: expanded.nets,
			Candidates: make([][]int, len(expanded.cands)),
			Len:        make([]int, len(expanded.cands)),
			Overhead:   make([]int64, len(expanded.cands)),
			WholeNS:    make([]int64, len(expanded.cands)),
		}
		for _, r := range x.list {
			out.Sizes = append(out.Sizes, r.size)
		}
		start := time.Now()
		q := prepare156(x, seq156(x.list), false)
		out.MinimaNS = time.Since(start).Nanoseconds()
		for i, d := range expanded.cands {
			if d == nil && i != 0 {
				continue
			}
			if d != nil {
				out.Len[i] = len(d.data)
				if len(current.cands) > 0 && current.cands[current.best] != nil && current.cands[current.best].sha == d.sha {
					out.Original = i
				}
			}
			start = time.Now()
			out.Candidates[i] = minima156(q, d)
			out.WholeNS[i] = time.Since(start).Nanoseconds()
			out.Overhead[i] = overhead156(d)
		}
		if len(current.cands) > 0 && current.cands[current.best] != nil && out.Original == 0 {
			t.Fatal("incumbent not present")
		}
		raw, e := json.Marshal(out)
		if e != nil {
			t.Fatal(e)
		}
		fmt.Printf("LR94MATRIX %s\n", raw)
	}
}
