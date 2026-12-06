package main

import (
	"cmp"
	"fmt"
	"slices"
	"testing"
	"time"
)

type weight156 struct {
	indices, weights []int
}

func segment156(indices []int, k int) weight156 {
	w := weight156{}
	k = min(k, len(indices))
	for j := range k {
		l, r := j*len(indices)/k, (j+1)*len(indices)/k
		w.indices = append(w.indices, indices[(l+r-1)/2])
		w.weights = append(w.weights, r-l)
	}
	return w
}
func sortBySize156(x fixture156, ix []int) []int {
	q := slices.Clone(ix)
	slices.SortStableFunc(q, func(a, b int) int { return cmp.Compare(x.list[a].size, x.list[b].size) })
	return q
}
func measureRank156(r trialReceipt156, p weight156, x fixture156, finalists []int, first, byBytes bool) (values []int64, ns int64) {
	begin := time.Now()
	v := make([]int64, len(r.cands))
	pre := prepare156(x, p.indices, first)
	var wholeBytes, probeBytes int64
	if byBytes {
		for _, c := range x.list {
			wholeBytes += c.size
		}
		for i, j := range p.indices {
			probeBytes += int64(p.weights[i]) * x.list[j].size
		}
	}
	for _, i := range finalists {
		d := r.cands[i]
		if d == nil && i != 0 {
			continue
		}
		for j, l := range minima156(pre, d) {
			v[i] += int64(l * p.weights[j])
		}
		if byBytes && probeBytes != 0 {
			v[i] = (v[i] * wholeBytes) / probeBytes
		}
		v[i] += overhead156(d)
	}
	return v, time.Since(begin).Nanoseconds()
}
func winner156(v []int64, finals []int) int {
	best := finals[0]
	for _, i := range finals[1:] {
		if v[i] < v[best] {
			best = i
		}
	}
	return best
}
func TestMA156RankControls(t *testing.T) {
	for _, x := range fixtureList156(t) {
		read := func(sum [32]byte) ([]byte, error) { return x.source[sum], nil }
		q := instrument156(x.list, read, nativeDictMaxBytes, true)
		if len(q.cands) == 0 {
			continue
		}
		ix := seq156(x.list)
		bySize := sortBySize156(x, ix)
		finals := []int{0}
		for i, d := range q.cands {
			if d != nil {
				finals = append(finals, i)
			}
		}
		var bestApprox []int
		if len(finals) > 1 {
			bestApprox = slices.Clone(finals[1:])
			slices.SortStableFunc(bestApprox, func(i, j int) int { return cmp.Compare(q.nets[j], q.nets[i]) })
		}
		oracleV, ot := measureRank156(q, segment156(ix, len(ix)), x, finals, false, false)
		oracle := winner156(oracleV, finals)
		fmt.Printf("MA156ORACLE %s %d %d %d %d\n", x.name, oracle, oracleV[oracle], oracleV[q.best]-oracleV[oracle], ot)
		for _, test := range []struct {
			name           string
			records        []int
			n              int
			first, byBytes bool
			finalists      []int
		}{
			{"order10", ix, 10, false, false, finals},
			{"size10", bySize, 10, false, false, finals},
			{"size16", bySize, 16, false, false, finals},
			{"size10bytes", bySize, 10, false, true, finals},
			{"size10first", bySize, 10, true, false, finals},
			{"top2size10", bySize, 10, false, false, append([]int{0}, bestApprox[:min(2, len(bestApprox))]...)},
			{"top3size10", bySize, 10, false, false, append([]int{0}, bestApprox[:min(3, len(bestApprox))]...)},
		} {
			v, ns := measureRank156(q, segment156(test.records, test.n), x, test.finalists, test.first, test.byBytes)
			w := winner156(v, test.finalists)
			fmt.Printf("MA156RANK %s %s %d %d %d %d\n", x.name, test.name, w, oracleV[w]-oracleV[oracle], len(test.finalists), ns)
		}
	}
}
