package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"
)

func oldJoined265(s *Store, m manifestV1, ing *ingestResult) (id string, sum [32]byte, err error) {
	ss := ing.seg
	if ss == nil {
		panic("test needs a staged segment")
	}
	ing.seg, ing.finish = nil, nil
	data, e := s.marshalManifest(m)
	if e != nil {
		ss.Abort()
		return "", sum, e
	}
	sum = sha256.Sum256(data)
	if len(data) > segInlineManifestMax {
		if e = ss.Flush(); e != nil {
			return "", sum, e
		}
		id, sum, e = s.publishManifest(m)
		if e != nil {
			e = fmt.Errorf("manifest publish failed: %w", e)
		}
		return id, sum, e
	}
	s.mpinManifest(m.ManifestUUID, sum, m.ObjectSHA256)
	if e = ss.commitWith(segRecord{sum: sum, data: data}); e != nil {
		return "", sum, fmt.Errorf("manifest publish failed: %w", e)
	}
	return m.ManifestUUID, sum, nil
}

func TestMA265JoinedPublicationPanel(t *testing.T) {
	for _, bin := range []bool{false, true} {
		s, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		s.writeBinaryManifests = bin
		for _, n := range []int{8 << 10, 72 << 10, 256 << 10} {
			payload := []byte(strings.Repeat("small joined test;", 8))
			objSum := sha256.Sum256(payload)
			fmtID := 0
			for r := range 7 {
				for j := range 3 {
					a := (r + j) % 3
					runtime.GC()
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					now := time.Now()
					for i := range 5 {
						res, e := s.ingestStream(bytes.NewReader(payload), true, ingestOptions{size: int64(len(payload)), overlapFlush: true})
						if e != nil || res.seg == nil {
							t.Fatal("missing real staged segment", bin, n, e)
						}
						m := buildManifestV1FromRefs(res.chunks, res.size, res.objSHA256, "0123456789abcdef0123456789abcdef", "application/octet-stream", map[string]string{"wide": strings.Repeat("a\"", n/2)})
						if objSum != res.objSHA256 {
							t.Fatal(i)
						}
						fmtID++
						m.ManifestUUID = fmt.Sprintf("00000000-0000-7000-8000-%012d", fmtID)
						var id string
						var sum [32]byte
						if a == 1 {
							id, sum, e = s.publishManifestJoined(m, &res)
						} else {
							id, sum, e = oldJoined265(s, m, &res)
						}
						if e != nil || id != m.ManifestUUID || res.finish != nil || res.seg != nil {
							t.Fatal(a, i, e)
						}
						stored, e := s.loadManifestBytes(id, sum)
						if e != nil || sha256.Sum256(stored) != sum {
							t.Fatal(a, i, e)
						}
						_, p := s.packLookup(sum)
						if p != (n < segInlineManifestMax) {
							t.Fatal(n, len(stored), p)
						}
					}
					ns := time.Since(now).Nanoseconds()
					runtime.ReadMemStats(&after)
					fmt.Printf("MA265 %v %d %d %d 5 %d %d\n", bin, n, r, a, after.TotalAlloc-before.TotalAlloc, ns)
				}
			}
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
	}
}
