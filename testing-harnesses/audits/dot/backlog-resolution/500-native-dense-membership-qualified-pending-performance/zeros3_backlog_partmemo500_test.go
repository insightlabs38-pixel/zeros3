package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"sync"
	"syscall"
	"testing"
	"time"
)

func (s *Store) legacy500ListPartsPage(bucket, key, uploadID string, partNumberMarker, maxParts int) (listPartsPage, error) {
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

func copy493(t *testing.T, src, dst string) {
	t.Helper()
	e := filepath.WalkDir(src, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(src, path)
		if e != nil {
			return e
		}
		p := filepath.Join(dst, rel)
		info, e := d.Info()
		if e != nil {
			return e
		}
		if d.IsDir() {
			return os.MkdirAll(p, info.Mode().Perm())
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("nonregular local fixture path")
		}
		a, e := os.Open(path)
		if e != nil {
			return e
		}
		defer a.Close()
		b, e := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, info.Mode().Perm())
		if e != nil {
			return e
		}
		_, e = io.Copy(b, a)
		if e == nil {
			e = b.Sync()
		}
		ce := b.Close()
		if e != nil {
			return e
		}
		return ce
	})
	if e != nil {
		t.Fatal(e)
	}
}
func part493(s *Store, key, id string, n int, b []byte) (string, error) {
	done := s.beginOp()
	defer done()
	tap := s.startMultipartHash("b", key, id, n)
	ing, e := s.ingestStream(tap.wrap(bytes.NewReader(b)), true, ingestOptions{size: int64(len(b)), noObject: tap == nil})
	if e != nil {
		return "", e
	}
	tap.finish(&ing)
	return s.commitPart("b", key, id, n, ing)
}
func p493Equal(a, b listPartsPage) bool {
	return a.truncated == b.truncated && a.nextPartNumberMarker == b.nextPartNumberMarker && slices.Equal(a.parts, b.parts)
}
func p493Pct(v []time.Duration, p int) time.Duration {
	slices.Sort(v)
	return v[max(0, (len(v)*p+99)/100-1)]
}
func p493CPU() float64 {
	var r syscall.Rusage
	if syscall.Getrusage(syscall.RUSAGE_SELF, &r) != nil {
		return -1
	}
	return float64(r.Utime.Sec+r.Stime.Sec) + float64(r.Utime.Usec+r.Stime.Usec)/1e6
}
func xml500Check(t *testing.T, s *Store, key, id string, marker, lim int) {
	t.Helper()
	page, e := s.legacy500ListPartsPage("b", key, id, marker, lim)
	if e != nil {
		t.Fatal(e)
	}
	result := listPartsResult{Bucket: "b", Key: key, UploadId: id, PartNumberMarker: marker, NextPartNumberMarker: page.nextPartNumberMarker, MaxParts: lim, IsTruncated: page.truncated}
	for _, p := range page.parts {
		result.Part = append(result.Part, partXML{PartNumber: p.partNumber, LastModified: iso8601(p.uploadedAt), ETag: `"` + p.etag + `"`, Size: p.size})
	}
	w := httptest.NewRecorder()
	srv := &Server{store: s}
	srv.handleListParts(w, "b", key, id, fmt.Sprintf("part-number-marker=%d&max-parts=%d", marker, lim))
	old := httptest.NewRecorder()
	writeXML(old, 200, result)
	if w.Code != old.Code || w.Header().Get("Content-Type") != old.Header().Get("Content-Type") || !bytes.Equal(w.Body.Bytes(), old.Body.Bytes()) {
		t.Fatal("exact native ordinary XML page")
	}
}
func TestBacklogPartMemo500(t *testing.T) {

	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	var fs syscall.Statfs_t
	if e := syscall.Statfs(root, &fs); e != nil {
		t.Fatal(e)
	}
	if int64(fs.Bavail)*int64(fs.Bsize) < 24<<20 {
		t.Skip("insufficient workspace reserve for two small native fixtures")
	}
	src, e := os.ReadFile(filepath.Join(root, "elf116-corpus/rg-15.1.0.elf"))
	if e != nil {
		t.Fatal(e)
	}
	t.Logf("source_sha=%x fs=%x", sha256.Sum256(src), fs.Type)
	// Build one actual closed fixture; every paired arm uses a fresh exact local copy.
	base, e := os.MkdirTemp(root, "zs-partpace493-base-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(base)
	s, e := OpenStore(base)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	ids := map[string]string{}
	for _, l := range []struct {
		key        string
		count, mul int
	}{{"dense", 3072, 1}, {"sparse", 2304, 4}} {
		id, e := s.CreateMultipartUpload("b", l.key, "application/octet-stream", nil)
		if e != nil {
			t.Fatal(e)
		}
		ids[l.key] = id
		for i := 1; i <= l.count; i++ {
			off := i * 7919 % (len(src) - 64)
			if _, e = part493(s, l.key, id, i*l.mul, src[off:off+64]); e != nil {
				t.Fatal(e)
			}
		}
	}
	o441Deep(t, s)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	for _, l := range []struct {
		key               string
		count, mul, readN int
		interval          time.Duration
	}{{"dense", 3072, 1, 512, time.Millisecond}, {"sparse", 2304, 4, 128, 4 * time.Millisecond}} {
		// ABBA, then BAAB, fixed offered count per lane and same staggered absolute schedule.
		order := []bool{false, true, true, false}
		for round, candidate := range order {
			func() {
				dir, e := os.MkdirTemp(root, "zs-partpace493-arm-")
				if e != nil {
					t.Fatal(e)
				}
				defer os.RemoveAll(dir)
				if e = syscall.Statfs(root, &fs); e != nil {
					t.Fatal(e)
				}
				if int64(fs.Bavail)*int64(fs.Bsize) < 12<<20 {
					t.Skip("insufficient remaining scratch for bounded local copy")
				}
				copy493(t, base, dir)
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer func() { s.Close() }()
				id := ids[l.key]

				for _, marker := range []int{0, l.mul * 170, l.mul * (l.count - 20), l.mul * l.count} {
					for _, limit := range []int{1, 64, 256, 1000} {
						a, e := s.legacy500ListPartsPage("b", l.key, id, marker, limit)
						if e != nil {
							t.Fatal(e)
						}
						b, e := s.ListPartsPage("b", l.key, id, marker, limit)
						if e != nil || !p493Equal(a, b) {
							t.Fatal("exact native page", e, marker, limit)
						}
					}
				}
				if !candidate {
					s.mu.Lock()
					s.uploads[id].partPageBits = nil
					s.mu.Unlock()
				}
				const writes = 96
				start := time.Now().Add(50 * time.Millisecond)
				var wg sync.WaitGroup
				rlat := make([][]time.Duration, 4)
				rqueue := make([][]time.Duration, 4)
				for w := range 4 {
					wg.Add(1)
					go func(w int) {
						defer wg.Done()
						rlat[w] = make([]time.Duration, 0, l.readN)
						rqueue[w] = make([]time.Duration, 0, l.readN)
						for i := 0; i < l.readN; i++ {
							schedule := start.Add(time.Duration(i)*l.interval + time.Duration(w)*l.interval/4)
							if wait := time.Until(schedule); wait > 0 {
								time.Sleep(wait)
							}
							at := time.Now()
							var p listPartsPage
							var e error
							if candidate {
								p, e = s.ListPartsPage("b", l.key, id, 0, 64)
							} else {
								p, e = s.legacy500ListPartsPage("b", l.key, id, 0, 64)
							}
							done := time.Now()
							if e != nil || len(p.parts) != 64 || !p.truncated || p.nextPartNumberMarker != 64*l.mul {
								t.Error("valid reader page", e)
								return
							}
							for k, v := range p.parts {
								if v.partNumber != (k+1)*l.mul {
									t.Error("reader order")
									return
								}
							}
							rlat[w] = append(rlat[w], done.Sub(at))
							rqueue[w] = append(rqueue[w], at.Sub(schedule))
						}
					}(w)
				}
				var wlat, wqueue []time.Duration
				var writeErr error
				cpu := p493CPU()
				for i := 0; i < writes; i++ {
					schedule := start.Add(time.Duration(i) * 5 * time.Millisecond)
					if wait := time.Until(schedule); wait > 0 {
						time.Sleep(wait)
					}
					// Same existing tail part numbers and paired round-independent bytes per arm.
					n := (l.count - i%64) * l.mul
					if i%2 == 0 {
						if l.mul == 1 {
							n = l.count + i/2 + 1
						} else {
							n = (l.count-i/2)*l.mul - 1
						}
					}
					off := (i*3709 + 2<<20) % (len(src) - 128)
					body := src[off : off+128]
					at := time.Now()
					_, e := part493(s, l.key, id, n, body)
					if e != nil {
						writeErr = e
						break
					}
					wlat = append(wlat, time.Since(at))
					wqueue = append(wqueue, at.Sub(schedule))
				}
				wg.Wait()
				if writeErr != nil {
					t.Fatal(writeErr)
				}
				elapsed := time.Since(start)
				cpu = p493CPU() - cpu
				var ra, rq []time.Duration
				for i := range rlat {
					ra = append(ra, rlat[i]...)
					rq = append(rq, rqueue[i]...)
				}
				if len(ra) != 4*l.readN || len(wlat) != writes {
					t.Fatal("offered count mismatch", len(ra), len(wlat))
				}
				s.mu.Lock()
				up := s.uploads[id]
				memoPresent := up.partPageBits != nil
				count := len(up.parts)
				minCount := up.partPageBitsMinCount
				s.mu.Unlock()
				expected := candidate && l.key == "dense"
				if memoPresent != expected || count != l.count+48 || (l.key == "sparse" && minCount <= count) {
					t.Fatal("ordinary native memo membership/count", memoPresent, expected, count, minCount)
				}
				a, e := s.legacy500ListPartsPage("b", l.key, id, (l.count-100)*l.mul, 100)
				if e != nil {
					t.Fatal(e)
				}
				b, e := s.ListPartsPage("b", l.key, id, (l.count-100)*l.mul, 100)
				if e != nil || !p493Equal(a, b) {
					t.Fatal("after replacement page", e)
				}
				for _, marker := range []int{0, (l.count - 100) * l.mul, l.count * l.mul, l.count*l.mul + 30} {
					aa, e := s.legacy500ListPartsPage("b", l.key, id, marker, 1000)
					if e != nil {
						t.Fatal(e)
					}
					bb, e := s.ListPartsPage("b", l.key, id, marker, 1000)
					if e != nil || !p493Equal(aa, bb) {
						t.Fatal("insert membership after writes", e, marker)
					}
				}
				o441Deep(t, s)
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				aa, e := s.legacy500ListPartsPage("b", l.key, id, (l.count-100)*l.mul, 100)
				if e != nil {
					t.Fatal(e)
				}
				bb, e := s.ListPartsPage("b", l.key, id, (l.count-100)*l.mul, 100)
				if e != nil || !p493Equal(aa, bb) {
					t.Fatal("after reopen page", e)
				}
				xml500Check(t, s, l.key, id, (l.count-100)*l.mul, 100)
				o441Deep(t, s)
				if e = s.AbortMultipartUpload("b", l.key, id); e != nil {
					t.Fatal(e)
				}
				fresh, e := s.CreateMultipartUpload("b", l.key, "application/octet-stream", nil)
				if e != nil {
					t.Fatal(e)
				}
				if _, e = part493(s, l.key, fresh, 1, []byte("fresh ordinary upload")); e != nil {
					t.Fatal(e)
				}
				freshOld, e := s.legacy500ListPartsPage("b", l.key, fresh, 0, 64)
				if e != nil {
					t.Fatal(e)
				}
				freshNew, e := s.ListPartsPage("b", l.key, fresh, 0, 64)
				if e != nil || !p493Equal(freshOld, freshNew) {
					t.Fatal("new upload exact", e)
				}
				t.Logf("shape=%s round=%d candidate=%t offered_reads=%d completed_reads=%d offered_writes=%d completed_writes=%d writer_p50=%s writer_p95=%s writer_p99=%s writer_queue_p95=%s reader_p95=%s reader_queue_p95=%s elapsed=%s core_seconds=%.6f", l.key, round, candidate, 4*l.readN, len(ra), writes, len(wlat), p493Pct(wlat, 50), p493Pct(wlat, 95), p493Pct(wlat, 99), p493Pct(wqueue, 95), p493Pct(ra, 95), p493Pct(rq, 95), elapsed, cpu)
			}()
		}
	}
}
