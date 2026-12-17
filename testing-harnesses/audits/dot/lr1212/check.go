package main

import (
	"fmt"
	"testing"
)

func (s *Store) rootGroupCutOnce(q []*rootCommitReq) int {
	if txnGroupMaxBytes <= 0 || !s.txnOn() {
		return len(q)
	}
	total, i := 0, 0
	for i < len(q) {
		start, b := i, 0
		for {
			for _, rec := range q[i].seg {
				b += len(rec.data)
			}
			i++
			if i == len(q) || q[i].lead != nil {
				break
			}
		}
		if start > 0 && total > 0 && total+b > txnGroupMaxBytes {
			return start
		}
		total += b
	}
	return i
}

// Preserve the hot path literally, but consume already counted submissions.
func (s *Store) rootGroupCutUseCount(q []*rootCommitReq) int {
	if txnGroupMaxBytes <= 0 || !s.txnOn() {
		return len(q)
	}
	total := 0
	for i := 0; i < len(q); i++ {
		r := q[i]
		if i > 0 && r.lead != nil && total > 0 {
			b, j := 0, i
			for ; j < len(q) && (j == i || q[j].lead == nil); j++ {
				for _, rec := range q[j].seg {
					b += len(rec.data)
				}
			}
			if total+b > txnGroupMaxBytes {
				return i
			}
			total += b
			i = j - 1
			continue
		}
		for _, rec := range r.seg {
			total += len(rec.data)
		}
	}
	return len(q)
}
func TestLR1212CutOnceParity(t *testing.T) {
	layouts := [][][]int{{{}}, {{0}, {0}}, {{2, 5}}, {{3}, {}, {12}}, {{99}}, {{0, 0, 0}, {4}}, {{12}, {0, 3}, {}, {9}}}
	payload := make([]byte, 99)
	lead := make(chan struct{})
	s := Store{txn: true}
	n := 0
	for _, h := range []bool{false, true} {
		for _, a := range layouts {
			for _, b := range layouts {
				for _, c := range layouts {
					for _, d := range layouts {
						parts := [][][]int{a, b, c, d}
						var q []*rootCommitReq
						for i, group := range parts {
							for j, req := range group {
								r := &rootCommitReq{}
								if j == 0 && (i > 0 || h) {
									r.lead = lead
								}
								for _, size := range req {
									r.seg = append(r.seg, segRecord{data: payload[:size]})
								}
								q = append(q, r)
							}
						}
						for _, cap := range []int{1, 5, 7, 12, 64, 256} {
							txnGroupMaxBytes = cap
							if x, y := s.rootGroupCut(q), s.rootGroupCutOnce(q); x != y {
								t.Fatalf("cut changed at cap=%d: %d vs %d", cap, x, y)
							}
							if x, y := s.rootGroupCut(q), s.rootGroupCutUseCount(q); x != y {
								t.Fatalf("cursor cut changed: %d vs %d", x, y)
							}
							n++
						}
					}
				}
			}
		}
	}
	if n != 28812 {
		t.Fatal(n)
	}
}

var cutOutput int

func BenchmarkLR1212Cut(b *testing.B) {
	for _, c := range []struct {
		name                 string
		heads, per, seg, cap int
	}{{"single", 1, 1, 4, 16 << 20}, {"wide-fit", 32, 4, 12, 16 << 20}, {"wide-cut", 32, 4, 12, 256 << 10}, {"zero", 32, 4, 0, 16 << 20}} {
		b.Run(c.name, func(b *testing.B) {
			s := Store{txn: true}
			txnGroupMaxBytes = c.cap
			var q []*rootCommitReq
			data, head := make([]byte, 4096), make(chan struct{})
			for i := 0; i < c.heads; i++ {
				for j := 0; j < c.per; j++ {
					r := &rootCommitReq{}
					if j == 0 {
						r.lead = head
					}
					for z := 0; z < c.seg; z++ {
						r.seg = append(r.seg, segRecord{data: data})
					}
					q = append(q, r)
				}
			}
			for i, fn := range []func([]*rootCommitReq) int{s.rootGroupCut, s.rootGroupCutOnce, s.rootGroupCutUseCount, s.rootGroupCut} {
				b.Run(fmt.Sprint(i), func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						cutOutput = fn(q)
					}
				})
			}
		})
	}
}
