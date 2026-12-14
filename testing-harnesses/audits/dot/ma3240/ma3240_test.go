package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"reflect"
	"testing"
)

func ma3240Fixture(t testing.TB, n int, damage bool) *Store {
	t.Helper()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	t.Cleanup(func() { s.Close() })
	must(s.CreateBucket("b"))
	payload := b4Body(1240, 100<<10)
	_, e = s.PutObject("b", "keeper", payload, "application/octet-stream", nil)
	must(e)
	cp, e := s.authWritePieces(context.Background(), payload)
	must(e)
	must(s.authPublish(&authRecord{SHA: sha256.Sum256(payload), Size: int64(len(payload)), Gen: 1, Form: authFormPin, Pieces: cp}))
	id, e := s.CreateMultipartUpload("b", "pending", "application/octet-stream", nil)
	must(e)
	_, e = s.UploadPart("b", "pending", id, 1, payload)
	must(e)
	s.mu.Lock()
	defer s.mu.Unlock()
	parts := s.uploads[id].parts
	raw := parts[1]
	if len(raw.chunks) == 0 {
		t.Fatal("part fixture must expose actual stored chunk refs")
	}
	for i := 2; i <= n; i++ {
		f := *raw
		f.partNumber = i
		if damage && i == n/2 {
			f.chunks = append(append([]chunkRef{}, raw.chunks...), chunkRef{SHA256: "not-a-sha", Length: 1})
			f.chunks = append(f.chunks, raw.chunks[0], chunkRef{SHA256: "another-malformed-digest", Length: 1})
		}
		parts[i] = &f
	}
	return s
}

func TestMA3240ExactMultipartReach(t *testing.T) {
	defer ma3240Fast.Store(false)
	for _, damage := range []bool{false, true} {
		t.Run(fmt.Sprint(damage), func(t *testing.T) {
			s := ma3240Fixture(t, 128, damage)
			type row struct {
				Scope       rootScope
				Bucket, Key string
				Refs        []chunkRef
			}
			run := func(observed, fast bool) (reachabilityResult, []row) {
				ma3240Fast.Store(fast)
				var rows []row
				opt := reachOpts{dependencies: true, snapRoots: true}
				if observed {
					opt.obs = func(sc rootScope, b, k string, refs []chunkRef) {
						rows = append(rows, row{sc, b, k, append([]chunkRef{}, refs...)})
					}
				}
				got, e := s.reachabilityScanOpts(opt)
				mustOK(t, e)
				return got, rows
			}
			for _, obs := range []bool{false, true} {
				a, aTrace := run(obs, false)
				b, bTrace := run(obs, true)
				if !reflect.DeepEqual(a, b) || !reflect.DeepEqual(aTrace, bTrace) {
					t.Fatalf("reachability differs observed=%v old=%+v new=%+v", obs, a.Issues, b.Issues)
				}
				if a.MultipartRootCount != 128 || a.directChunks == nil {
					t.Fatal("required counters not exercised")
				}
				if damage && len(a.Issues) != 2 {
					t.Fatal("must validate and report both bad refs", a.Issues)
				}
			}
			t.Logf("MA3240 exact multipart checks rows=128 bad_refs=%v observers=2", damage)
		})
	}
}

var ma3240Sink reachabilityResult

func BenchmarkMA3240MultipartProof(b *testing.B) {
	for _, n := range []int{128, 1024, 10000} {
		s := ma3240Fixture(b, n, false)
		for arm := 0; arm < 3; arm++ {
			b.Run(fmt.Sprintf("%d/arm%d", n, arm), func(b *testing.B) {
				ma3240Fast.Store(arm == 1)
				b.Cleanup(func() { ma3240Fast.Store(false) })
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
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
