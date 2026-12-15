package main

import (
	"fmt"
	"math"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"
)

func (s *Store) ma2410StockPage(bucket, key, uploadID string, partNumberMarker, maxParts int) (listPartsPage, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	up, err := s.lookupUploadLocked(bucket, key, uploadID)
	if err != nil {
		return listPartsPage{}, err
	}
	if maxParts <= 0 {
		return listPartsPage{}, nil
	}
	nums := make([]int, 0, len(up.parts))
	for n := range up.parts {
		if n > partNumberMarker {
			nums = append(nums, n)
		}
	}
	sort.Ints(nums)

	var page listPartsPage
	if len(nums) > maxParts {
		page.truncated = true
		nums = nums[:maxParts]
	}
	page.parts = make([]*multipartPart, len(nums))
	for i, n := range nums {
		page.parts[i] = up.parts[n]
	}
	if page.truncated {
		page.nextPartNumberMarker = nums[len(nums)-1]
	}
	return page, nil
}

func ma2410Upload(count, stride int) *Store {
	u := &multipartUpload{uploadID: "u", bucket: "b", key: "k", parts: make(map[int]*multipartPart, count)}
	for i := 0; i < count; i++ {
		n := 1 + i*stride
		if n > maxPartNumber {
			panic("bad fixture bounds")
		}
		u.parts[n] = &multipartPart{partNumber: n, size: int64(i + 1), etag: "original"}
	}
	return &Store{uploads: map[string]*multipartUpload{"u": u}}
}

func TestMA2410PartPagePreservesOrder(t *testing.T) {
	for _, shape := range [][2]int{{0, 1}, {8, 393}, {128, 78}, {2499, 4}, {7849, 1}, {10000, 1}} {
		s := ma2410Upload(shape[0], shape[1])
		for _, outside := range []bool{false, true} {
			if outside {
				// Defensive comparison of private typed state only; the accelerator
				// must not broaden the method's purpose by hiding historical inputs.
				s.uploads["u"].parts[10001] = &multipartPart{partNumber: 10001, etag: "old-shape"}
				s.uploads["u"].parts[-3] = &multipartPart{partNumber: -3, etag: "old-shape"}
			}
			for _, marker := range []int{math.MinInt, -1, 0, 1, 63, 64, 1025, 4433, 8877, 9999, 10000, math.MaxInt} {
				for _, limit := range []int{0, 1, 37, 511, 1000, 10000, math.MaxInt} {
					want, e := s.ma2410StockPage("b", "k", "u", marker, limit)
					mustOK(t, e)
					got, e := s.ListPartsPage("b", "k", "u", marker, limit)
					mustOK(t, e)
					if !reflect.DeepEqual(want, got) {
						t.Fatal("part page differs", shape, outside, marker, limit)
					}
				}
			}
		}
	}
}
func (s *Store) ma2411StockMultipartUploads(bucket, prefix, delimiter, keyMarker, uploadIDMarker string, maxUploads int) (listMultipartUploadsPage, error) {
	s.mu.Lock()
	if _, ok := s.buckets[bucket]; !ok {
		s.mu.Unlock()
		return listMultipartUploadsPage{}, errNoSuchBucket
	}
	var out []*multipartUpload
	for _, up := range s.uploads {
		if up.bucket == bucket && strings.HasPrefix(up.key, prefix) {
			out = append(out, up)
		}
	}
	s.mu.Unlock()
	sort.Slice(out, func(i, j int) bool {
		if out[i].key != out[j].key {
			return out[i].key < out[j].key
		}
		return out[i].uploadID < out[j].uploadID
	})

	var page listMultipartUploadsPage
	if maxUploads <= 0 {
		return page, nil
	}
	if keyMarker == "" {
		uploadIDMarker = ""
	}

	var lastGroupPrefix string
	haveGroup := false
	var lastKey, lastUploadID string
	haveLast := false
	for _, up := range out {
		if !afterMultipartMarker(up.key, up.uploadID, keyMarker, uploadIDMarker) {
			continue
		}
		remainder := up.key[len(prefix):]
		if delimiter != "" {
			if idx := strings.Index(remainder, delimiter); idx >= 0 {
				cp := prefix + remainder[:idx+len(delimiter)]
				if cp <= keyMarker || (haveGroup && cp == lastGroupPrefix) {
					// Either already surfaced as this exact CommonPrefix on
					// an earlier page (cp <= keyMarker: see the doc comment
					// above), or another member of the group this page has
					// already emitted (haveGroup): in both cases this
					// upload adds no new result unit, but it does advance
					// the cursor past it.
					lastKey, lastUploadID = up.key, up.uploadID
					haveLast = true
					continue
				}
				if len(page.uploads)+len(page.commonPrefixes) >= maxUploads {
					page.truncated = true
					break
				}
				page.commonPrefixes = append(page.commonPrefixes, cp)
				lastGroupPrefix = cp
				haveGroup = true
				lastKey, lastUploadID = up.key, up.uploadID
				haveLast = true
				continue
			}
		}
		if len(page.uploads)+len(page.commonPrefixes) >= maxUploads {
			page.truncated = true
			break
		}
		page.uploads = append(page.uploads, up)
		lastKey, lastUploadID = up.key, up.uploadID
		haveLast = true
	}
	if page.truncated && haveLast {
		page.nextKeyMarker = lastKey
		page.nextUploadIDMarker = lastUploadID
	}
	return page, nil
}

func ma2411Uploads(n int) *Store {
	s := &Store{uploads: make(map[string]*multipartUpload, n), buckets: map[string]*bucketEntry{"b": {}}}
	for i := range n {
		id := fmt.Sprintf("%08d", i)
		bank := i % 32
		ordinal := i / 64
		key := fmt.Sprintf("account-%02d/%05d/file", bank, ordinal)
		if bank%5 == 0 {
			key = fmt.Sprintf("account-%02d/%05d||file", bank, ordinal)
		}
		bucket := "b"
		if i%17 == 0 {
			bucket = "other"
		}
		s.uploads[id] = &multipartUpload{uploadID: id, bucket: bucket, key: key}
	}
	return s
}

func TestMA2411ExactCursorFilter(t *testing.T) {
	s := ma2411Uploads(8192)
	for _, prefix := range []string{"", "account-", "account-01/", "account-10/00000"} {
		for _, delim := range []string{"", "/", "||"} {
			for _, after := range []string{"", "account-00/", "account-01/00021/file", "account-01/00050", "account-10/00100||file", "z"} {
				for _, id := range []string{"", "00002000", "99999999"} {
					for _, limit := range []int{0, 1, 2, 19, 1000} {
						want, e := s.ma2411StockMultipartUploads("b", prefix, delim, after, id, limit)
						mustOK(t, e)
						got, e := s.ListMultipartUploads("b", prefix, delim, after, id, limit)
						mustOK(t, e)
						if !reflect.DeepEqual(want, got) {
							t.Fatalf("page differs prefix=%q delim=%q marker=%q id=%q max=%d", prefix, delim, after, id, limit)
						}
					}
				}
			}
		}
	}
	if _, e := s.ListMultipartUploads("absent", "", "", "", "", 0); e != errNoSuchBucket {
		t.Fatal("bucket validation skipped", e)
	}
}

func TestMA3558CurrentOwnerMethodCosts(t *testing.T) {
	rounds, reps := 4, 12
	for _, shape := range []struct {
		name                          string
		psize, stride, pmarker, limit int
		umarker                       string
	}{
		{"dense-part32", 10000, 1, 0, 32, ""},
		{"late-part", 10000, 1, 8800, 1000, ""},
		{"wide-upload-tail", 0, 0, 0, 1000, "account-30/00500/file"},
		{"wide-upload-first", 0, 0, 0, 1000, "*"},
	} {
		t.Run(shape.name, func(t *testing.T) {
			var check func(bool)
			if shape.psize > 0 {
				s := ma2410Upload(shape.psize, shape.stride)
				want, e := s.ma2410StockPage("b", "k", "u", shape.pmarker, shape.limit)
				mustOK(t, e)
				check = func(on bool) {
					var got listPartsPage
					var e error
					if on {
						got, e = s.ListPartsPage("b", "k", "u", shape.pmarker, shape.limit)
					} else {
						got, e = s.ma2410StockPage("b", "k", "u", shape.pmarker, shape.limit)
					}
					mustOK(t, e)
					if len(got.parts) != len(want.parts) || got.truncated != want.truncated || got.nextPartNumberMarker != want.nextPartNumberMarker {
						t.Fatal("method page changed")
					}
				}
			} else {
				s := ma2411Uploads(65536)
				m := shape.umarker
				id := "00033000"
				if m == "*" {
					m, id = "", ""
				}
				want, e := s.ma2411StockMultipartUploads("b", "", "", m, id, shape.limit)
				mustOK(t, e)
				check = func(on bool) {
					var got listMultipartUploadsPage
					var e error
					if on {
						got, e = s.ListMultipartUploads("b", "", "", m, id, shape.limit)
					} else {
						got, e = s.ma2411StockMultipartUploads("b", "", "", m, id, shape.limit)
					}
					mustOK(t, e)
					if !reflect.DeepEqual(got, want) {
						t.Fatal("upload listing page changed")
					}
				}
			}
			for r := 0; r < rounds; r++ {
				for _, m := range []int{r % 2, 1 - r%2} {
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					st := time.Now()
					for i := 0; i < reps; i++ {
						check(m != 0)
					}
					ns := time.Since(st).Nanoseconds()
					runtime.ReadMemStats(&b)
					t.Logf("MA3558 price shape=%s r=%d mode=%d ns=%d alloc=%d reps=%d", shape.name, r, m, ns, b.TotalAlloc-a.TotalAlloc, reps)
				}
			}
		})
	}
	t.Log("MA3558 exact: current-owner bounded part and upload pagination oracles")
}
