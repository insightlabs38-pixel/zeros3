package main

import (
	"crypto/sha256"
	"fmt"
	"runtime"
	"testing"
	"time"
)

var result260 manifestV1

func TestMA260ConfirmTiming(t *testing.T) {
	for _, bin := range []bool{false, true} {
		s, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		s.writeBinaryManifests = bin
		for _, n := range []int{512, 16384} {
			refs := make([]chunkRef, n)
			for i := range refs {
				refs[i] = chunkRef{SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprint(i)))), Length: 8}
			}
			m := buildManifestV1FromRefs(refs, int64(n*8), sha256.Sum256([]byte("fixed confirmation")), "f8", "application/octet-stream", nil)
			id, h, e := s.publishManifest(m)
			if e != nil {
				t.Fatal(e)
			}
			_, proof, e := s.loadManifestProof260(id, h, nil)
			if e != nil || proof != (n == 512) {
				t.Fatal(n, proof, e)
			}
			count := 96
			if !proof {
				count = 7
			}
			for r := range 11 {
				for q := range 3 {
					arm := (q + r) % 3
					runtime.GC()
					read := s.readVerifiedManifestBase260
					if arm == 1 {
						read = s.readVerifiedManifest
					}
					start := time.Now()
					for range count {
						result260, e = read(id, h)
						if e != nil {
							t.Fatal(e)
						}
					}
					fmt.Printf("CONFIRM %v %d %d %d %d %d\n", bin, n, r, arm, count, time.Since(start).Nanoseconds())
				}
			}
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
	}
}
