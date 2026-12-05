package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func ma52Digest(i int) [32]byte {
	return sha256.Sum256(binary.LittleEndian.AppendUint64(nil, uint64(i)))
}
func ma52Inputs(n, w int, shape string) ([]*authRecord, map[string]bool) {
	rs := make([]*authRecord, n)
	for i := range rs {
		r := &authRecord{Form: authFormPin, Pieces: make([]authPiece, w)}
		if i%2 == 0 {
			r.Form = authFormDelta
		}
		for j := range r.Pieces {
			r.Pieces[j] = authPiece{SHA: ma52Digest(i*w + j), Len: 4096}
		}
		rs[i] = r
	}
	bad := map[string]bool{"unrelated": true}
	for i := range rs {
		if w == 0 {
			continue
		}
		j := 0
		want := false
		switch shape {
		case "early":
			want = true
		case "late":
			j = w - 1
			want = true
		case "upper":
			want = true
		}
		if i%4 != 0 {
			continue
		}
		text := hex.EncodeToString(rs[i].Pieces[j].SHA[:])
		if shape == "upper" {
			text = strings.ToUpper(text)
		}
		bad[text] = want
	}
	if shape == "over" {
		for i := 0; i < 4200; i++ {
			x := ma52Digest(10_000_000 + i)
			bad[hex.EncodeToString(x[:])] = true
		}
		if n > 0 && w > 0 {
			x := rs[n-1].Pieces[w-1].SHA
			bad[hex.EncodeToString(x[:])] = true
		}
	}
	return rs, bad
}
func ma52Oracle(records []*authRecord, damage map[string]bool) []bool {
	got := make([]bool, len(records))
	for i, r := range records {
		for _, p := range r.Pieces {
			if damage[fmt.Sprintf("%x", p.SHA)] {
				got[i] = true
				break
			}
		}
	}
	return got
}
func TestMA52Membership(t *testing.T) {
	h := sha256.New()
	n := 0
	for _, size := range []int{0, 1, 32, 512} {
		for _, w := range []int{0, 1, 8, 257} {
			for _, sh := range []string{"none", "early", "late", "upper", "over"} {
				r, d := ma52Inputs(size, w, sh)
				got, e := ma52Membership(r, d)
				if e != nil || !reflect.DeepEqual(got, ma52Oracle(r, d)) {
					t.Fatalf("len=%d width=%d case=%s memberships differ err=%v", size, w, sh, e)
				}
				for _, v := range got {
					if v {
						h.Write([]byte{1})
					} else {
						h.Write([]byte{0})
					}
				}
				n++
			}
		}
	}
	t.Logf("MA52MEMBERSHIP cases=%d digest=%x", n, h.Sum(nil))
}

var ma52Results []bool

func BenchmarkMA52Membership(b *testing.B) {
	for _, sz := range []struct{ n, w int }{{16, 4}, {512, 32}, {512, 257}} {
		for _, sh := range []string{"none", "late", "over"} {
			b.Run(fmt.Sprintf("N%d/W%d/%s", sz.n, sz.w, sh), func(b *testing.B) {
				r, d := ma52Inputs(sz.n, sz.w, sh)
				b.ReportAllocs()
				for b.Loop() {
					var e error
					ma52Results, e = ma52Membership(r, d)
					if e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
