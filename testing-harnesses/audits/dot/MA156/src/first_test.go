package main

import (
	"fmt"
	"testing"
	"time"
)

func TestMA156ExactFirst(t *testing.T) {
	for _, x := range fixtureList156(t) {
		read := func(sum [32]byte) ([]byte, error) { return x.source[sum], nil }
		q := instrument156(x.list, read, nativeDictMaxBytes, true)
		if len(q.cands) <= 1 {
			continue
		}
		ids := seq156(x.list)
		finals := []int{0}
		for i, d := range q.cands {
			if d != nil {
				finals = append(finals, i)
			}
		}
		prices, _ := measureRank156(q, segment156(ids, len(ids)), x, finals, false, false)
		oracle := winner156(prices, finals)
		modes := []struct {
			name string
			f    func([]compactCandidate, func([32]byte) ([]byte, error), int, bool) trialReceipt156
		}{
			{"base", instrument156}, {"framed", instrumentframed156}, {"capped", instrumentcapped156},
		}
		for rep := 0; rep < 3; rep++ {
			for j := range modes {
				m := modes[(j+rep)%len(modes)]
				start := time.Now()
				r := m.f(x.list, read, nativeDictMaxBytes, true)
				ns := time.Since(start).Nanoseconds()
				if len(r.cands) != len(q.cands) {
					t.Fatalf("candidate set changed on %s", x.name)
				}
				for i, d := range r.cands {
					if (d == nil) != (q.cands[i] == nil) || d != nil && d.sha != q.cands[i].sha {
						t.Fatalf("candidate order changed on %s", x.name)
					}
				}
				fmt.Printf("MA156FIRST %s %d %s %d %d %d\n", x.name, rep, m.name, r.best, prices[r.best]-prices[oracle], ns)
			}
		}
	}
}
