package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func ma50RebaseFixture(t testing.TB, n, width int, real bool) ([]*authRecord, map[[32]byte]int) {
	t.Helper()
	var ids [][32]byte
	var raw []byte
	if real {
		root := os.Getenv("MA50_FIXTURES")
		if root == "" {
			t.Skip("MA50_FIXTURES missing")
		}
		var e error
		raw, e = os.ReadFile(filepath.Join(root, "nginx.tar"))
		if e != nil {
			t.Fatal(e)
		}
	}
	for j := 0; j < n+width; j++ {
		if real {
			p := j * 901 % (len(raw) - 281)
			ids = append(ids, sha256.Sum256(raw[p:p+281]))
		} else {
			ids = append(ids, sha256.Sum256(binary.LittleEndian.AppendUint64(nil, uint64(j))))
		}
	}
	out := make([]*authRecord, n)
	want := map[[32]byte]int{}
	for i := range out {
		kind := byte(authFormPin)
		if i%2 != 0 {
			kind = authFormDelta
		}
		r := &authRecord{Form: kind, Pieces: make([]authPiece, width)}
		seen := map[[32]byte]bool{}
		for j := range r.Pieces {
			k := ids[(i+(j/3)*13)%len(ids)]
			r.Pieces[j] = authPiece{SHA: k, Len: int64(i + j + 1)}
			if !seen[k] {
				seen[k] = true
				want[k]++
			}
		}
		out[i] = r
	}
	return out, want
}
func TestMA50RebaseCensus(t *testing.T) {
	for _, real := range []bool{false, true} {
		for _, w := range []int{0, 1, 14, 3170} {
			rs, want := ma50RebaseFixture(t, 55, w, real)
			// Add a small row after the oversized scratch threshold; count its shared
			// key once again because it belongs to a different record.
			if w > 0 {
				p := rs[0].Pieces[0]
				rs = append(rs, &authRecord{Form: authFormDelta, Pieces: []authPiece{p, p}})
				want[p.SHA]++
			}
			got, e := ma50Census(rs)
			if e != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("census mismatch real=%t w=%d got=%d want=%d err=%v", real, w, len(got), len(want), e)
			}
			t.Logf("MA50CENSUS authentic=%t width=%d objects=%d unique=%d", real, w, len(rs), len(got))
		}
	}
}

var ma50Refs map[[32]byte]int

func BenchmarkMA50Census(b *testing.B) {
	for _, w := range []int{1, 24, 256} {
		b.Run(fmt.Sprintf("W%d", w), func(b *testing.B) {
			rs, _ := ma50RebaseFixture(b, 512, w, true)
			b.ReportAllocs()
			for b.Loop() {
				var e error
				ma50Refs, e = ma50Census(rs)
				if e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
