package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"testing"
	"unsafe"
)

func ma3244Direct(s *Store, bucket string, budget int, after func()) (ma3230Arena, bool) {
	if budget < 0 || budget > 4<<20 {
		return ma3230Arena{}, false
	}
	headers := make([]ma3227Header, 0, 128)
	const rowSize = int(unsafe.Sizeof(ma3230Row{}))
	nNames, minimum := 0, 0
	ok := func() bool {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.buckets[bucket] == nil {
			return false
		}
		if len(s.buckets) == 1 {
			const headerSize = int(unsafe.Sizeof(ma3227Header{}))
			if n := min(len(s.uploads), budget/headerSize); n > cap(headers) {
				headers = make([]ma3227Header, 0, n)
			}
		}
		for _, u := range s.uploads {
			if u.bucket != bucket {
				continue
			}
			n := len(u.key) + len(u.uploadID)
			if n+rowSize+24 > budget-minimum {
				return false
			}
			minimum += n + rowSize + 24
			nNames += n
			headers = append(headers, ma3227Header{u.key, u.uploadID, u.createdAt})
		}
		return true
	}()
	if !ok {
		return ma3230Arena{}, false
	}
	if after != nil {
		after()
	}
	slices.SortFunc(headers, func(a, b ma3227Header) int {
		if c := cmp.Compare(a.key, b.key); c != 0 {
			return c
		}
		return cmp.Compare(a.id, b.id)
	})
	var names, stamps strings.Builder
	names.Grow(nNames)
	stamps.Grow(24 * len(headers))
	rows := make([]ma3230Row, len(headers))
	charge := nNames + rowSize*len(headers)
	var tmp [32]byte
	for i, h := range headers {
		p := appendISO8601(tmp[:0], h.initiated)
		if len(p) > budget-charge {
			return ma3230Arena{}, false
		}
		charge += len(p)
		stamps.Write(p)
		start := names.Len()
		names.WriteString(h.key)
		mid := names.Len()
		names.WriteString(h.id)
		rows[i] = ma3230Row{uint32(start), uint32(mid), uint32(names.Len()), uint32(stamps.Len())}
	}
	return ma3230Arena{names.String(), stamps.String(), rows, charge}, true
}

func TestMA3244FusedCaptureExact(t *testing.T) {
	for label, f := range ma3216Load(t) {
		t.Run(label, func(t *testing.T) {
			s := ma3216Store(f)
			v := ma3239View{s: s, build: ma3244Direct}
			for i := 0; i < 120; i++ {
				if i > 0 {
					m := f.edits[(i*71)%len(f.edits)]
					v.change(m.u, m.live)
				}
				key := f.rows[(i*17)%len(f.rows)]
				for _, n := range []int{1, 32, 1000} {
					a, e := v.page(key.key, key.uploadID, n)
					mustOK(t, e)
					z, e := ma3239Live(s, key.key, key.uploadID, n)
					mustOK(t, e)
					if !ma3239Equal(a, z) {
						t.Fatal("fused cold capture changed page", i, n)
					}
				}
			}
			a, ok := ma3227New(s, "b", 4<<20, nil)
			if !ok {
				t.Fatal("first capture rejected")
			}
			want, ok := ma3230Freeze(a, 4<<20)
			if !ok {
				t.Fatal("freeze rejected")
			}
			got, ok := ma3244Direct(s, "b", want.charged, nil)
			if !ok || got.keys != want.keys || got.times != want.times || got.charged != want.charged || !slices.Equal(got.rows, want.rows) {
				t.Fatal("fused storage bytes not identical")
			}
			if _, ok := ma3244Direct(s, "b", want.charged-1, nil); ok {
				t.Fatal("logical cap violation")
			}
			t.Log("MA3244 exact pages=360 and identical arena bytes")
		})
	}
}
func BenchmarkMA3244ColdChurn(b *testing.B) {
	for label, f := range ma3216Load(b) {
		for _, edit := range []bool{false, true} {
			for arm := 0; arm < 3; arm++ {
				b.Run(fmt.Sprintf("%s/%v/arm%d", label, edit, arm), func(b *testing.B) {
					b.ReportAllocs()
					for j := 0; j < b.N; j++ {
						v := ma3239View{s: ma3216Store(f)}
						if arm == 1 {
							v.build = ma3244Direct
						}
						for i := 0; i < 48; i++ {
							if edit && i > 0 {
								m := f.edits[(i*71)%len(f.edits)]
								v.change(m.u, m.live)
							}
							k := f.rows[(i*13)%len(f.rows)]
							var e error
							ma3239Sink, e = v.page(k.key, k.uploadID, 32)
							if e != nil {
								b.Fatal(e)
							}
						}
					}
				})
			}
		}
	}
}
