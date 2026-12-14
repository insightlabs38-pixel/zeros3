package main

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func ma3247Shape(t testing.TB, size, uploads, wide int, damaged bool) *Store {
	t.Helper()
	s := ma3240Fixture(t, 1, false)
	ids := make([]string, uploads)
	for i := range ids {
		var e error
		ids[i], e = s.CreateMultipartUpload("b", fmt.Sprintf("test/upload/%06d", i), "application/octet-stream", nil)
		if e != nil {
			t.Fatal(e)
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var raw *multipartPart
	for _, u := range s.uploads {
		if len(u.parts) == 1 {
			raw = u.parts[1]
			break
		}
	}
	if raw == nil {
		t.Fatal("real reference required")
	}
	for i, id := range ids {
		n := size
		if i == uploads/2 && wide > 0 {
			n = wide
		}
		u := s.uploads[id]
		for j := 0; j < n; j++ {
			k := 1 + j*2
			if n > 5000 {
				k = j + 1
			}
			f := *raw
			f.partNumber = k
			if damaged && j%11 == 2 {
				f.chunks = append(append([]chunkRef{}, raw.chunks...), chunkRef{SHA256: "invalid test digest", Length: 1})
			}
			u.parts[k] = &f
		}
	}
	return s
}

func TestMA3247PartSortExact(t *testing.T) {
	defer ma3247Scratch.Store(false)
	ma3240Fast.Store(true)
	defer ma3240Fast.Store(false)
	for _, n := range []int{0, 1, 8, 34} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			s := ma3247Shape(t, n, 24, 1100, true)
			type row struct {
				key  string
				refs []chunkRef
			}
			run := func(changed, observed bool) (reachabilityResult, []row) {
				var trace []row
				ma3247Scratch.Store(changed)
				opt := reachOpts{dependencies: true, snapRoots: true}
				if observed {
					opt.obs = func(sc rootScope, b, k string, refs []chunkRef) {
						if sc == scopeMultipart {
							trace = append(trace, row{b + "/" + k, append([]chunkRef{}, refs...)})
						}
					}
				}
				result, e := s.reachabilityScanOpts(opt)
				mustOK(t, e)
				if !observed {
					// Independent captures walk the upload map in unrelated
					// order. Normalize only inter-upload order, preserving
					// all within-upload diagnostic order and multiplicity.
					key := func(v VerifyIssue) string { k, _, _ := strings.Cut(v.Subject, "/part"); return k }
					sort.SliceStable(result.Issues, func(i, j int) bool { return key(result.Issues[i]) < key(result.Issues[j]) })
				}
				return result, trace
			}
			for _, observed := range []bool{false, true} {
				a, x := run(false, observed)
				b, y := run(true, observed)
				if !reflect.DeepEqual(a, b) || !reflect.DeepEqual(x, y) || len(b.Issues) == 0 || b.MultipartRootCount != 24*n-n+1101 {
					t.Fatalf("not identical: %d roots; %d diagnostics; %d callbacks", b.MultipartRootCount, len(b.Issues), len(y))
				}
			}
			t.Logf("MA3247 exact rosters=%d original-size=%d", 24, n)
		})
	}
}

func BenchmarkMA3247PartSort(b *testing.B) {
	ma3240Fast.Store(true)
	defer ma3240Fast.Store(false)
	for _, x := range [][3]int{{0, 128, 0}, {1, 2048, 0}, {8, 1024, 0}, {34, 256, 0}, {10000, 1, 0}, {8, 512, 2100}} {
		s := ma3247Shape(b, x[0], x[1], x[2], false)
		for arm := 0; arm < 3; arm++ {
			b.Run(fmt.Sprintf("%d_%d_%d/arm%d", x[0], x[1], x[2], arm), func(b *testing.B) {
				ma3247Scratch.Store(arm == 1)
				defer ma3247Scratch.Store(false)
				b.ReportAllocs()
				for range b.N {
					var e error
					ma3240Sink, e = s.reachabilityScanOpts(reachOpts{dependencies: true, snapRoots: true})
					if e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
