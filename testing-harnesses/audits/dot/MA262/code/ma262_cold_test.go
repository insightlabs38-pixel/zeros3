package main

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func (s *Store) loadServedManifestReference262(id string, wantSHA [32]byte) (*servedManifest, error) {
	data, err := s.loadManifestBytes(id, wantSHA)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errManifestUnavailable, err)
	}
	if sha256.Sum256(data) != wantSHA {
		return nil, fmt.Errorf("%w: manifest %s hash mismatch", errManifestUnavailable, id)
	}
	sm, err := parseServedManifestReference262(data, id, wantSHA)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errManifestUnavailable, err)
	}
	return sm, nil
}
func TestMA262ColdStorePanel(t *testing.T) {
	for _, bin := range []bool{false, true} {
		s, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		s.writeBinaryManifests = bin
		for _, n := range []int{1, 32, 512, 16384} {
			rows := make([]chunkRef, n)
			for i := range rows {
				rows[i] = chunkRef{SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprint(i, " native")))), Length: 8}
			}
			m := buildManifestV1FromRefs(rows, int64(n*8), sha256.Sum256([]byte("MA262 cold")), "0123456789abcdef0123456789abcdef", "application/octet-stream", nil)
			id, h, e := s.publishManifest(m)
			if e != nil {
				t.Fatal(e)
			}
			_, pack := s.packLookup(h)
			if pack != (n < 1024) {
				t.Fatal("fixture moved", bin, n, pack)
			}
			a, e := s.loadServedManifestReference262(id, h)
			b, f := s.loadServedManifest(id, h)
			if e != nil || f != nil || !reflect.DeepEqual(a, b) {
				t.Fatal(bin, n, e, f)
			}
			count := 80
			if n > 1024 {
				count = 7
			}
			for r := range 9 {
				for j := range 3 {
					arm := (r + j) % 3
					read := s.loadServedManifestReference262
					if arm == 1 {
						read = s.loadServedManifest
					}
					runtime.GC()
					var h0, h1 runtime.MemStats
					runtime.ReadMemStats(&h0)
					start := time.Now()
					for range count {
						compactSink262, e = read(id, h)
						if e != nil {
							t.Fatal(e)
						}
					}
					ns := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&h1)
					fmt.Printf("COLD %v %d %v %d %d %d %d %d\n", bin, n, pack, r, arm, count, h1.TotalAlloc-h0.TotalAlloc, ns)
				}
			}
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
	}
}
