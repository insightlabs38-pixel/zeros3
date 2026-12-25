package main

import (
	"bytes"
	"fmt"
	"maps"
	"runtime"
	"syscall"
	"testing"
	"time"
)

var uploadCounts905Mode bool

func (s *Store) ensureCounts905() {
	if s.uploadCounts905 == nil {
		s.uploadCounts905 = map[string]int{}
		for _, u := range s.uploads {
			s.uploadCounts905[u.bucket]++
		}
	}
}
func (s *Store) countUpload905(b string) int { s.ensureCounts905(); return s.uploadCounts905[b] }
func (s *Store) trackRemove905(id string) {
	if !uploadCounts905Mode {
		return
	}
	s.ensureCounts905()
	if u := s.uploads[id]; u != nil {
		s.uploadCounts905[u.bucket]--
		if s.uploadCounts905[u.bucket] == 0 {
			delete(s.uploadCounts905, u.bucket)
		}
	}
}
func (s *Store) trackUpload905(id, b string) {
	if !uploadCounts905Mode {
		return
	}
	s.trackRemove905(id)
	s.uploadCounts905[b]++
}
func cpu905() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func exact905(t *testing.T, s *Store) {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureCounts905()
	m := map[string]int{}
	for _, u := range s.uploads {
		m[u.bucket]++
	}
	if !maps.Equal(m, s.uploadCounts905) {
		t.Fatal("exact derived live-session counts", m, s.uploadCounts905)
	}
}
func TestBacklogUploadCounts905(t *testing.T) {
	for _, n := range []int{0, 128, 4096, 16384} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			dir := t.TempDir()
			uploadCounts905Mode = false
			defer func() { uploadCounts905Mode = false }()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			must := func(e error) {
				if e != nil {
					t.Fatal(e)
				}
			}
			must(s.CreateBucket("other"))
			must(s.CreateBucket("probe"))
			for j := 0; j < n; j++ {
				_, e := s.CreateMultipartUpload("other", fmt.Sprintf("pending-%05d", j), "", nil)
				must(e)
			}
			// Actual native bucket deletion/recreation, and ordinary create/abort costs.
			for rep := 0; rep < 4; rep++ {
				for j := 0; j < 2; j++ {
					mode := (rep + j) % 2
					uploadCounts905Mode = mode == 1
					s.mu.Lock()
					s.uploadCounts905 = nil
					at, cpu := time.Now(), cpu905()
					if uploadCounts905Mode {
						s.ensureCounts905()
					}
					built, buildCPU := time.Since(at), cpu905()-cpu
					s.mu.Unlock()
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at, cpu = time.Now(), cpu905()
					for k := 0; k < 32; k++ {
						must(s.DeleteBucket("probe"))
						must(s.CreateBucket("probe"))
					}
					wall, spent := time.Since(at), cpu905()-cpu
					runtime.ReadMemStats(&b)
					t.Logf("delete905 n=%d pair=%d mode=%d loops=32 rebuildcpu=%s rebuildwall=%s cpu=%s wall=%s alloc=%d", n, rep, mode, buildCPU, built, spent, wall, b.TotalAlloc-a.TotalAlloc)
					runtime.GC()
					runtime.ReadMemStats(&a)
					at, cpu = time.Now(), cpu905()
					for k := 0; k < 64; k++ {
						key := fmt.Sprintf("cycle-%d", k)
						u, e := s.CreateMultipartUpload("probe", key, "", nil)
						must(e)
						must(s.AbortMultipartUpload("probe", key, u))
					}
					wall, spent = time.Since(at), cpu905()-cpu
					runtime.ReadMemStats(&b)
					t.Logf("mutate905 n=%d pair=%d mode=%d loops=64 cpu=%s wall=%s alloc=%d", n, rep, mode, spent, wall, b.TotalAlloc-a.TotalAlloc)
					if uploadCounts905Mode {
						exact905(t, s)
					}
				}
			}
			uploadCounts905Mode = true
			s.mu.Lock()
			s.uploadCounts905 = nil
			s.ensureCounts905()
			s.mu.Unlock()
			u, e := s.CreateMultipartUpload("probe", "part", "", nil)
			must(e)
			if e = s.DeleteBucket("probe"); e != errBucketNotEmpty {
				t.Fatal("active same-bucket refusal", e)
			}
			payload := bytes.Repeat([]byte("owned native payload"), 1024)
			done := s.beginOp()
			ing, e := s.ingestStream(bytes.NewReader(payload), true, ingestOptions{size: int64(len(payload))})
			if e == nil {
				_, e = s.commitPart("probe", "part", u, 1, ing)
			}
			done()
			must(e)
			s.mu.Lock()
			etag := s.uploads[u].parts[1].etag
			s.mu.Unlock()
			_, _, e = s.CompleteMultipartUpload("probe", "part", u, []completedPart{{PartNumber: 1, ETag: etag}})
			must(e)
			exact905(t, s)
			if e = s.DeleteBucket("probe"); e != errBucketNotEmpty {
				t.Fatal("nonempty object refusal", e)
			}
			must(s.DeleteObject("probe", "part"))
			must(s.DeleteBucket("probe"))
			must(s.CreateBucket("probe"))
			_, e = s.createMultipartUpload("probe", "old", "", nil, time.Now().Add(-72*time.Hour))
			must(e)
			expired, e := s.expireMultipart(t.Context(), &multipartExpiryRule{Bucket: "probe", Days: 1}, time.Now().UTC())
			must(e)
			if expired != 1 {
				t.Fatal("actual expiry", expired)
			}
			exact905(t, s)
			must(s.DeleteBucket("probe"))
			must(s.Close())
			s, e = OpenStore(dir)
			must(e)
			defer s.Close()
			exact905(t, s)
			if len(s.uploads) != n {
				t.Fatal("actual checkpoint/journal reopen", len(s.uploads), n)
			}
			deep, e := s.Verify(true)
			must(e)
			if !deep.OK() {
				t.Fatal("ordinary native deep", deep.Issues)
			}
			t.Logf("native905 n=%d exact active count after native complete/expiry/delete/recreate/reopen", n)
		})
	}
}
func TestBacklogUploadCountReplacement905(t *testing.T) {
	uploadCounts905Mode = true
	defer func() { uploadCounts905Mode = false }()
	s := &Store{uploads: map[string]*multipartUpload{}}
	s.trackUpload905("same", "a")
	s.uploads["same"] = &multipartUpload{bucket: "a"}
	exact905(t, s)
	s.trackUpload905("same", "b")
	s.uploads["same"] = &multipartUpload{bucket: "b"}
	exact905(t, s)
	s.trackRemove905("same")
	delete(s.uploads, "same")
	exact905(t, s)
}
