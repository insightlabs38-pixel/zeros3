package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func (s *Store) oldServing271(id string, wantSHA [32]byte) (*servedManifest, error) {
	raw, e := s.loadManifestBytes(id, wantSHA)
	if e != nil {
		return nil, fmt.Errorf("%w: %v", errManifestUnavailable, e)
	}
	if sha256.Sum256(raw) != wantSHA {
		return nil, fmt.Errorf("%w: manifest %s hash mismatch", errManifestUnavailable, id)
	}
	sm, e := parseServedManifest(raw, id, wantSHA)
	if e != nil {
		return nil, fmt.Errorf("%w: %v", errManifestUnavailable, e)
	}
	return sm, nil
}
func TestMA271ServingProofPanel(t *testing.T) {
	for _, bin := range []bool{false, true} {
		s, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		s.writeBinaryManifests = bin
		for _, n := range []int{1, 32, 512, 16384} {
			refs := make([]chunkRef, n)
			for i := range refs {
				refs[i] = chunkRef{fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprint("MA271", i)))), 8}
			}
			body := buildManifestV1FromRefs(refs, int64(n*8), [32]byte{}, "valid-tag", "application/octet-stream", map[string]string{"comment": strings.Repeat("test", 16)})
			id, h, e := s.publishManifest(body)
			if e != nil {
				t.Fatal(e)
			}
			checked := true
			raw, e := s.loadManifestBytesProof271(id, h, nil, &checked)
			if e != nil || checked != (n < 1024) || sha256.Sum256(raw) != h {
				t.Fatal(bin, n, checked, e)
			}
			old, e := s.oldServing271(id, h)
			new, f := s.loadServedManifest(id, h)
			if e != nil || f != nil || !reflect.DeepEqual(old, new) {
				t.Fatal(bin, n, e, f)
			}
			if !checked {
				// UUID-file fallback is a trusted local test fixture; ensure exact error order.
				path := filepath.Join(s.root, "manifests", id+".json")
				if e = os.WriteFile(path, []byte("not the recorded manifest"), 0600); e != nil {
					t.Fatal(e)
				}
				_, e = s.oldServing271(id, h)
				_, f = s.loadServedManifest(id, h)
				if e == nil || fmt.Sprint(e) != fmt.Sprint(f) || !strings.Contains(e.Error(), "hash mismatch") {
					t.Fatal(n, e, f)
				}
				if e = os.WriteFile(path, raw, 0600); e != nil {
					t.Fatal(e)
				}
			}
			count := 96
			if n > 1024 {
				count = 9
			}
			for r := range 11 {
				for j := range 3 {
					a := (r + j) % 3
					read := s.oldServing271
					if a == 1 {
						read = s.loadServedManifest
					}
					runtime.GC()
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					begin := time.Now()
					for range count {
						if _, e = read(id, h); e != nil {
							t.Fatal(e)
						}
					}
					ns := time.Since(begin).Nanoseconds()
					runtime.ReadMemStats(&m1)
					fmt.Printf("MA271 %v %d %v %d %d %d %d %d\n", bin, n, checked, r, a, count, m1.TotalAlloc-m0.TotalAlloc, ns)
				}
			}
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
	}
}
