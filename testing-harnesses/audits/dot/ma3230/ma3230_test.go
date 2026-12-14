package main

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"
	"unsafe"
)

type ma3230Row struct{ start, middle, end, stampEnd uint32 }
type ma3230Arena struct {
	keys, times string
	rows        []ma3230Row
	charged     int
}

func ma3230Freeze(a ma3224Arena, budget int) (ma3230Arena, bool) {
	if budget < 0 || budget > 4<<20 {
		return ma3230Arena{}, false
	}
	charge := len(a.keys) + len(a.rows)*int(unsafe.Sizeof(ma3230Row{}))
	if charge > budget {
		return ma3230Arena{}, false
	}
	var stamp strings.Builder
	stamp.Grow(min(budget-charge, len(a.rows)*24))
	rows := make([]ma3230Row, len(a.rows))
	var scratch [32]byte
	for i, r := range a.rows {
		iso := appendISO8601(scratch[:0], r.initiated)
		if len(iso) > budget-charge {
			return ma3230Arena{}, false
		}
		charge += len(iso)
		stamp.Write(iso)
		rows[i] = ma3230Row{r.start, r.middle, r.end, uint32(stamp.Len())}
	}
	return ma3230Arena{a.keys, stamp.String(), rows, charge}, true
}
func (a ma3230Arena) page(key, id string, lim int) ([]uploadXML, string, string, bool) {
	if lim <= 0 {
		return nil, "", "", false
	}
	if key == "" {
		id = ""
	}
	i := sort.Search(len(a.rows), func(i int) bool {
		r := a.rows[i]
		return afterMultipartMarker(a.keys[r.start:r.middle], a.keys[r.middle:r.end], key, id)
	})
	n := min(len(a.rows)-i, lim)
	out := make([]uploadXML, n)
	var start uint32
	if i > 0 {
		start = a.rows[i-1].stampEnd
	}
	for j := 0; j < n; j++ {
		r := a.rows[i+j]
		out[j] = uploadXML{Key: a.keys[r.start:r.middle], UploadId: a.keys[r.middle:r.end], Initiated: a.times[start:r.stampEnd]}
		start = r.stampEnd
	}
	if i+n == len(a.rows) {
		return out, "", "", false
	}
	return out, out[n-1].Key, out[n-1].UploadId, true
}
func TestMA3230CanonicalDetachedPages(t *testing.T) {
	for label, s := range ma3224Fixtures(t) {
		t.Run(label, func(t *testing.T) {
			base, ok := ma3224New(s, "b", 4<<20)
			if !ok {
				t.Fatal("unexpected admission")
			}
			fresh, ok := ma3230Freeze(base, 4<<20)
			if !ok {
				t.Fatal("timestamp admission")
			}
			if fresh.charged != base.charged {
				t.Fatal("ordinary ISO row charge should tie", base.charged, fresh.charged)
			}
			if _, ok := ma3230Freeze(base, fresh.charged-1); ok {
				t.Fatal("undercharged timestamps")
			}
			for _, marker := range []string{"", "a", "same/猫<&", "src/", "zzzz"} {
				for _, id := range []string{"", "custom-0", "custom-2", "zz"} {
					for _, n := range []int{0, 1, 8, 32, 1000} {
						a, ka, ia, ta := base.page(marker, id, n)
						b, kb, ib, tb := fresh.page(marker, id, n)
						if ka != kb || ia != ib || ta != tb || !slices.Equal(a, b) {
							t.Fatal("canonical signed projection differs", marker, id, n)
						}
					}
				}
			}
			t.Logf("MA3230 exact pages=100 logical_bytes=%d rows=%d", fresh.charged, len(fresh.rows))
		})
	}
}
func TestMA3230FallbackWidthChargesActualBytes(t *testing.T) {
	// Such years aren't written by ordinary multipart JSON journals,
	// but the projection should retain the exact existing fallback.
	at := time.Date(10003, 1, 2, 3, 4, 5, 123456789, time.UTC)
	base := ma3224Arena{keys: "ku", rows: []ma3224Row{{0, 1, 2, at}}, charged: int(unsafe.Sizeof(ma3224Row{})) + 2}
	got, ok := ma3230Freeze(base, 4<<20)
	if !ok || got.charged <= base.charged || got.times != iso8601(at) {
		t.Fatal("extended date was not charged and rendered exactly")
	}
	if _, ok := ma3230Freeze(base, base.charged); ok {
		t.Fatal("extended timestamp undercharged")
	}
}
func BenchmarkMA3230TimestampArena(b *testing.B) {
	for label, s := range ma3224Fixtures(b) {
		for _, mode := range []string{"base", "frozen", "freeze"} {
			for _, limit := range []int{1, 32, 1000} {
				if mode == "freeze" && limit != 1 {
					continue
				}
				b.Run(fmt.Sprintf("%s/%s/%d", label, mode, limit), func(b *testing.B) {
					a, ok := ma3224New(s, "b", 4<<20)
					if !ok {
						b.Fatal("base rejected")
					}
					f, ok := ma3230Freeze(a, 4<<20)
					if !ok {
						b.Fatal("freeze rejected")
					}
					b.ReportAllocs()
					b.ResetTimer()
					for j := 0; j < b.N; j++ {
						switch mode {
						case "base":
							p, _, _, _ := a.page("", "", limit)
							ma3224Sink = len(p)
						case "frozen":
							p, _, _, _ := f.page("", "", limit)
							ma3224Sink = len(p)
						case "freeze":
							p, ok := ma3230Freeze(a, 4<<20)
							if !ok {
								b.Fatal("repeat freeze rejected")
							}
							ma3224Sink = len(p.rows)
						}
					}
				})
			}
		}
	}
}
