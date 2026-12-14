package main

import (
	"cmp"
	"fmt"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"
	"unsafe"
)

type ma3224Row struct {
	start, middle, end uint32
	initiated          time.Time
}
type ma3224Arena struct {
	keys    string
	rows    []ma3224Row
	charged int
}

func ma3224Sort(a, b *multipartUpload) int {
	return cmp.Or(cmp.Compare(a.key, b.key), cmp.Compare(a.uploadID, b.uploadID))
}
func ma3224New(s *Store, bucket string, budget int) (ma3224Arena, bool) {
	if budget < 0 || budget > 4<<20 {
		return ma3224Arena{}, false
	}
	const rowSize = int(unsafe.Sizeof(ma3224Row{}))
	size, n := 0, 0
	var keys strings.Builder
	var rows []ma3224Row
	ok := func() bool {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.buckets[bucket] == nil {
			return false
		}
		for _, u := range s.uploads {
			if u.bucket != bucket {
				continue
			}
			for _, charge := range []int{len(u.key), len(u.uploadID), rowSize} {
				if charge > budget-size {
					return false
				}
				size += charge
			}
			n++
		}
		if n == 0 {
			return true
		}
		keys.Grow(size - n*rowSize)
		rows = make([]ma3224Row, 0, n)
		for _, u := range s.uploads {
			if u.bucket != bucket {
				continue
			}
			j := keys.Len()
			keys.WriteString(u.key)
			k := keys.Len()
			keys.WriteString(u.uploadID)
			rows = append(rows, ma3224Row{uint32(j), uint32(k), uint32(keys.Len()), u.createdAt})
		}
		return true
	}()
	if !ok {
		return ma3224Arena{}, false
	}
	a := ma3224Arena{keys.String(), rows, size}
	slices.SortFunc(a.rows, func(l, r ma3224Row) int {
		return cmp.Or(cmp.Compare(a.keys[l.start:l.middle], a.keys[r.start:r.middle]), cmp.Compare(a.keys[l.middle:l.end], a.keys[r.middle:r.end]))
	})
	return a, true
}
func (a ma3224Arena) page(key, id string, lim int) ([]uploadXML, string, string, bool) {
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
	sized := a.rows[i : i+n]
	out := make([]uploadXML, len(sized))
	for j, r := range sized {
		out[j] = uploadXML{Key: a.keys[r.start:r.middle], UploadId: a.keys[r.middle:r.end], Initiated: iso8601(r.initiated)}
	}
	if i+n == len(a.rows) {
		return out, "", "", false
	}
	return out, out[n-1].Key, out[n-1].UploadId, true
}

func ma3224Exact(t *testing.T, s *Store, a ma3224Arena, key, id string, n int) {
	t.Helper()
	goal, e := s.ListMultipartUploads("b", "", "", key, id, n)
	mustOK(t, e)
	out, k, i, tr := a.page(key, id, n)
	if k != goal.nextKeyMarker || i != goal.nextUploadIDMarker || tr != goal.truncated || len(out) != len(goal.uploads) {
		t.Fatal("bounded page metadata drift")
	}
	for j, expect := range goal.uploads {
		if got := out[j]; got.Key != expect.key || got.UploadId != expect.uploadID || got.Initiated != iso8601(expect.createdAt) {
			t.Fatal("detached identity differs")
		}
	}
}
func ma3224Fixtures(t testing.TB) map[string]*Store {
	t.Helper()
	out := map[string]*Store{}
	for label, f := range ma3216Load(t) {
		s := ma3216Store(f)
		for i, k := range []string{"a", "a", "same/猫<&", "same/猫<&/x", "zz-" + strings.Repeat("w", 1020)} {
			id := fmt.Sprintf("custom-%d", i)
			s.uploads[id] = &multipartUpload{bucket: "b", key: k, uploadID: id, createdAt: time.Unix(1653123400+int64(i), 67005000).In(time.FixedZone("test", -14400))}
		}
		out[label] = s
	}
	return out
}
func TestMA3224ArenaPages(t *testing.T) {
	for label, s := range ma3224Fixtures(t) {
		t.Run(label, func(t *testing.T) {
			a, ok := ma3224New(s, "b", 4<<20)
			if !ok {
				t.Fatal("small holdout over budget")
			}
			if a.charged != len(a.rows)*int(unsafe.Sizeof(ma3224Row{}))+len(a.keys) {
				t.Fatal("incorrect charge")
			}
			if _, ok := ma3224New(s, "b", a.charged-1); ok {
				t.Fatal("over-budget input admitted")
			}
			if _, ok := ma3224New(s, "b", a.charged); !ok {
				t.Fatal("exact planned limit refused")
			}
			for _, key := range []string{"", "a", "same/猫<&", "src/", "zz", "zzzz"} {
				for _, id := range []string{"", "custom-0", "custom-2", "zz"} {
					for _, n := range []int{0, 1, 3, 32, 1000} {
						ma3224Exact(t, s, a, key, id, n)
					}
				}
			}
			t.Logf("MA3224 exact_pages=120 rows=%d charged=%d name_bytes=%d", len(a.rows), a.charged, len(a.keys))
		})
	}
}

var ma3224Sink int

func BenchmarkMA3224ArenaCosts(b *testing.B) {
	for label, s := range ma3224Fixtures(b) {
		for _, mode := range []string{"capture-pointer", "capture-arena", "warm-arena"} {
			b.Run(label+"/"+mode, func(b *testing.B) {
				a, ok := ma3224New(s, "b", 4<<20)
				if !ok {
					b.Fatal("over budget")
				}
				b.ReportAllocs()
				b.ResetTimer()
				for j := 0; j < b.N; j++ {
					switch mode {
					case "capture-pointer":
						s.mu.Lock()
						rows := make([]*multipartUpload, 0, len(s.uploads))
						for _, u := range s.uploads {
							if u.bucket == "b" {
								rows = append(rows, u)
							}
						}
						s.mu.Unlock()
						slices.SortFunc(rows, ma3224Sort)
						ma3224Sink = len(rows)
					case "capture-arena":
						a, ok := ma3224New(s, "b", 4<<20)
						if !ok {
							b.Fatal("over budget")
						}
						ma3224Sink = len(a.rows)
					default:
						p, _, _, _ := a.page("src", "", 32)
						ma3224Sink = len(p)
					}
				}
			})
		}
	}
}
