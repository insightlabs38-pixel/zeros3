package main

import "testing"

// Prices top-container pieces only, not base reads or computation.
type ma4196ContainerShadow struct {
	obj    *ncNumcoreObject
	pieces []authPiece
	total  int64
}

func ma4196Shadow(t *testing.T, ps *pieceSeq) *ma4196ContainerShadow {
	t.Helper()
	obj, e := ncNumcoreOpenObject(ps, ps.size)
	mustOK(t, e)
	obj.r = nil // Only validated immutable metadata survives this scope.
	return &ma4196ContainerShadow{obj: obj, total: ps.size}
}
func (s *ma4196ContainerShadow) bytes(off, n int64) (int64, int64) {
	if s == nil {
		return 0, 0
	}
	seen := make(map[[32]byte]int64)
	type marked struct{ start, end int64 }
	dir := s.total - s.obj.DirLen - ncNumcore_zTrailLen
	spans := []marked{{0, 4}, {dir, s.total}}
	end, prev := off+n, int64(0)
	overlaps := func(a, b int64) bool { return a < end && b > off && b > a }
	if s.obj.GapPLen > 0 {
		for _, x := range s.obj.T {
			if overlaps(prev, x.Off) {
				spans = append(spans, marked{4, 4 + s.obj.GapPLen})
				break
			}
			prev = x.Off + x.Len
		}
		if prev == 0 && len(s.obj.T) == 0 || overlaps(prev, s.obj.FileLen) {
			spans = append(spans, marked{4, 4 + s.obj.GapPLen})
		}
	}
	var winCount int64
	for _, t := range s.obj.T {
		winCount += int64(len(t.W))
		if !overlaps(t.Off, t.Off+t.Len) {
			continue
		}
		w := t.Win * int64(t.unit())
		poff := t.pOff
		for j, q := range t.W {
			a := t.Off + int64(j)*w
			if overlaps(a, min(a+w, t.Off+t.Len)) && q.PLen > 0 {
				spans = append(spans, marked{poff, poff + q.PLen})
			}
			poff += q.PLen
		}
	}
	p := int64(0)
	for _, piece := range s.pieces {
		for _, v := range spans {
			if p < v.end && p+piece.Len > v.start {
				seen[piece.SHA] = piece.Len
				break
			}
		}
		p += piece.Len
	}
	var actual int64
	for _, n := range seen {
		actual += n
	}
	approx := int64(0)
	k := min(max(1, winCount), 1024)
	for i := int64(0); i < k; i++ {
		l, h := s.obj.FileLen*i/k, s.obj.FileLen*(i+1)/k
		if overlaps(l, h) {
			approx += s.total*(i+1)/k - s.total*i/k
		}
	}
	return actual, approx
}
