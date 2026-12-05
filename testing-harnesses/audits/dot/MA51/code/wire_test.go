package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"testing"
)

func ma51Records(n, w int) ([]*authRecord, map[[32]byte]bool) {
	rows := make([]*authRecord, n)
	held := map[[32]byte]bool{}
	keys := make([][32]byte, n*2+w+1)
	for i := range keys {
		keys[i] = sha256.Sum256(binary.LittleEndian.AppendUint64(nil, uint64(i)))
		if i%19 == 0 {
			held[keys[i]] = true
		}
	}
	for i := range rows {
		r := &authRecord{SHA: keys[i], Form: authFormPin, Size: int64(w * 4096), Gen: 1, Pieces: make([]authPiece, w)}
		for j := range w {
			r.Pieces[j] = authPiece{keys[(i*3+j/2)%len(keys)], 4096}
		}
		rows[i] = r
	}
	return rows, held
}
func ma51Len(n uint64) int64 {
	var b [binary.MaxVarintLen64]byte
	return int64(binary.PutUvarint(b[:], n))
}
func TestMA51ExactPlan(t *testing.T) {
	for _, c := range []struct{ n, w int }{{1, 1}, {27, 29}, {255, 263}, {512, 324}} {
		rows, held := ma51Records(c.n, c.w)
		for _, thin := range []bool{false, true} {
			h := held
			if !thin {
				h = nil
			}
			var s *Store
			got, e := s.planAuthorityClosure(rows, h)
			if e != nil {
				t.Fatal(e)
			}
			expected := int64(len(authXferMagic)+sha256.Size) + ma51Len(uint64(len(rows)))
			chunks := make([]authPiece, 0)
			seen := map[[32]byte]struct{}{}
			for _, r := range rows {
				d, e := r.marshal()
				if e != nil {
					t.Fatal(e)
				}
				expected += ma51Len(uint64(len(d))) + int64(len(d))
				for _, p := range r.Pieces {
					if _, ok := seen[p.SHA]; ok || h[p.SHA] {
						continue
					}
					seen[p.SHA] = struct{}{}
					chunks = append(chunks, p)
					expected += sha256.Size + ma51Len(uint64(p.Len)) + p.Len
				}
			}
			expected += ma51Len(uint64(len(chunks)))
			if expected != got.size || len(chunks) != len(got.chunks) {
				t.Fatalf("size/chunk count %d/%d expected %d/%d", got.size, len(got.chunks), expected, len(chunks))
			}
			sum := sha256.New()
			for i := range chunks {
				q := ma51Piece(got, i)
				if q != chunks[i] {
					t.Fatalf("wrong first reference n=%d w=%d position=%d", c.n, c.w, i)
				}
				sum.Write(q.SHA[:])
			}
			t.Logf("MA51PLAN n=%d w=%d thin=%t bytes=%d chunks=%d refs=%x", c.n, c.w, thin, got.size, len(chunks), sum.Sum(nil))
		}
	}
}

var ma51Sink authClosureWire

func BenchmarkMA51Plan(b *testing.B) {
	for _, c := range []struct{ n, w int }{{1, 1}, {32, 24}, {512, 324}} {
		b.Run(fmt.Sprintf("N%d/W%d", c.n, c.w), func(b *testing.B) {
			rows, held := ma51Records(c.n, c.w)
			b.ReportAllocs()
			var s *Store
			for b.Loop() {
				var e error
				ma51Sink, e = s.planAuthorityClosure(rows, held)
				if e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
