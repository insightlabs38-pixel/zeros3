package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMA3570ActualAssembly(t *testing.T) {
	useProductionLayout(t)
	for _, packed := range []bool{false, true} {
		t.Run(fmt.Sprint(packed), func(t *testing.T) {
			if packed {
				setDirectPack(t, 1<<20, 1<<20, false)
			}
			s, dir := dpOpenStore(t)
			body := genRandomBytes(60193, 11<<20)
			id, e := s.CreateMultipartUpload("b", "mp", "application/octet-stream", nil)
			mustOK(t, e)
			var requested []completedPart
			prev := 0
			for i, end := range []int{(5 << 20) + 79, (10 << 20) + 125, len(body)} {
				etag, e := s.UploadPart("b", "mp", id, i+1, body[prev:end])
				mustOK(t, e)
				requested = append(requested, completedPart{PartNumber: i + 1, ETag: etag})
				prev = end
			}
			s.mu.Lock()
			var parts []*multipartPart
			for i := range requested {
				parts = append(parts, s.uploads[id].parts[i+1])
			}
			s.mu.Unlock()
			if packed {
				p, _ := dpCounts(t, dir)
				if p == 0 {
					t.Fatal("missing packed fixture")
				}
			}
			upper := make([]*multipartPart, len(parts))
			for i, old := range parts {
				q := *old
				q.chunks = append([]chunkRef(nil), old.chunks...)
				for j := range q.chunks {
					q.chunks[j].SHA256 = strings.ToUpper(q.chunks[j].SHA256)
				}
				upper[i] = &q
			}
			defer func() { ma3570ReuseText = false }()
			check := func(got, expected ingestResult) {
				t.Helper()
				if !reflect.DeepEqual(got.chunks, expected.chunks) || got.size != int64(len(body)) || got.objSHA256 != sha256.Sum256(body) {
					t.Fatal("assembled canonical output changed")
				}
			}
			ma3570ReuseText = false
			expected, e := s.assembleMultipart(parts, int64(len(body)), nil, 0, nil)
			mustOK(t, e)
			pairs := 5
			if os.Getenv("MA3570_RACE") == "1" {
				pairs = 1
			}
			for r := 0; r < pairs; r++ {
				seq := []int{0, 1, 2}
				if r%2 != 0 {
					seq = []int{2, 1, 0}
				}
				for _, m := range seq {
					runtime.GC()
					var a, b runtime.MemStats
					ma3570ReuseText = m == 1
					runtime.ReadMemStats(&a)
					ts := time.Now()
					got, e := s.assembleMultipart(parts, int64(len(body)), nil, 0, nil)
					ns := time.Since(ts).Nanoseconds()
					runtime.ReadMemStats(&b)
					mustOK(t, e)
					check(got, expected)
					t.Logf("MA3570 price packed=%v r=%d mode=%d ns=%d alloc=%d refs=%d", packed, r, m, ns, b.TotalAlloc-a.TotalAlloc, len(got.chunks))
				}
			}
			ma3570ReuseText = true
			normalized, e := s.assembleMultipart(upper, int64(len(body)), nil, 0, nil)
			mustOK(t, e)
			check(normalized, expected)
			entry, _, e := s.CompleteMultipartUpload("b", "mp", id, requested)
			mustOK(t, e)
			_, read, e := s.GetObject("b", "mp")
			mustOK(t, e)
			if !bytes.Equal(body, read) || !reflect.DeepEqual(mustManifestFor(t, s, entry).Chunks, expected.chunks) {
				t.Fatal("complete read or canonical chunks mismatch")
			}
		})
	}
	t.Log("MA3570 exact: actual loose/packed assembly, uppercase normalization and final publication")
}
