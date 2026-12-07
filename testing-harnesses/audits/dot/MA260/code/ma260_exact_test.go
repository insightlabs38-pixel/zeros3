package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestMA260ExactProvenance(t *testing.T) {
	for _, kind := range []string{"json", "binary"} {
		s, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		s.writeBinaryManifests = kind == "binary"
		var totalPaths int
		for _, n := range []int{1, 32, 512, 16384} {
			refs := make([]chunkRef, 0, n)
			for i := range n {
				refs = append(refs, chunkRef{SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprint(i)))), Length: 8})
			}
			m := buildManifestV1FromRefs(refs, int64(n*8), sha256.Sum256([]byte("MA260 object")), "f8", "application/octet-stream", nil)
			id, sha, e := s.publishManifest(m)
			if e != nil {
				t.Fatal(e)
			}
			base, e := s.readVerifiedManifest(id, sha)
			if e != nil {
				t.Fatal(e)
			}
			_, proof, e := s.loadManifestProof260(id, sha, nil)
			if e != nil {
				t.Fatal(e)
			}
			if proof {
				totalPaths++
			}
			k := 64
			if n > 1024 {
				k = 12
			}
			for rep := range 7 {
				for j := range 4 {
					mode := (rep + j) % 4
					runtime.GC()
					var x, y runtime.MemStats
					runtime.ReadMemStats(&x)
					start := time.Now()
					for range k {
						var got manifestV1
						var e error
						if mode == 2 {
							got, e = s.readVerifiedManifest(id, sha)
						} else {
							got, e = s.readVerifiedManifestBase260(id, sha)
						}
						checked := proof
						if e != nil || !reflect.DeepEqual(base, got) || mode == 2 && checked != proof {
							t.Fatal(kind, n, mode, checked, e)
						}
					}
					ns := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&y)
					fmt.Printf("MA260 %s %d %v %d %d %d %d %d\n", kind, n, proof, rep, mode, k, y.TotalAlloc-x.TotalAlloc, ns)
				}
			}
		}
		if totalPaths == 0 {
			t.Fatal("CAS provenance not exercised", kind)
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	id := "00000000-0000-7000-8000-000000000071"
	p := filepath.Join(s.root, "manifests", id+".json")
	for _, data := range [][]byte{[]byte("{"), []byte("{}"), []byte("{\"metadata\":[]}")} {
		if e = os.WriteFile(p, data, 0600); e != nil {
			t.Fatal(e)
		}
		want := sha256.Sum256([]byte("different"))
		_, proof, e := s.loadManifestProof260(id, want, nil)
		if e != nil || proof {
			t.Fatal("direct file classified as verified", proof, e)
		}
		orig, oe := s.readVerifiedManifestBase260(id, want)
		got, ge := s.readVerifiedManifest(id, want)
		checked := proof
		if checked || oe == nil || ge == nil || oe.Error() != ge.Error() || !reflect.DeepEqual(orig, got) {
			t.Fatal("direct fallback mismatch", checked, oe, ge)
		}
	}
}

func (s *Store) readVerifiedManifestBase260(id string, wantSHA [32]byte) (manifestV1, error) {
	man, manBytes, err := s.readManifestSHA(id, wantSHA)
	if err != nil {
		return manifestV1{}, fmt.Errorf("%w: %v", errManifestUnavailable, err)
	}
	if gotSum := sha256.Sum256(manBytes); gotSum != wantSHA {
		return manifestV1{}, fmt.Errorf("%w: manifest %s hash mismatch", errManifestUnavailable, id)
	}
	return man, nil
}

func TestMA260ExactCorruptPackFallback(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	m := buildManifestV1FromRefs([]chunkRef{{SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte("body"))), Length: 4}}, 4, sha256.Sum256([]byte("body")), "tag", "application/octet-stream", nil)
	id, sum, e := s.publishManifest(m)
	if e != nil {
		t.Fatal(e)
	}
	good, proof, e := s.loadManifestProof260(id, sum, nil)
	if e != nil || !proof {
		t.Fatal("need packed manifest", proof, e)
	}
	var handles packHandles
	borrowed, eligible, e := s.loadManifestProof260(id, sum, &handles)
	handles.close()
	if e != nil || eligible || sha256.Sum256(borrowed) != sum {
		t.Fatal("borrowed return had proof", eligible, e)
	}
	loc, ok := s.packLookup(sum)
	if !ok {
		t.Fatal("missing packed path")
	}
	f, e := os.OpenFile(s.packSnap().packs[loc.pack].path, os.O_RDWR, 0600)
	if e != nil {
		t.Fatal(e)
	}
	var prev [1]byte
	if _, e = f.ReadAt(prev[:], int64(loc.off)); e != nil {
		_ = f.Close()
		t.Fatal(e)
	}
	if _, e = f.WriteAt([]byte{prev[0] ^ 1}, int64(loc.off)); e != nil {
		_ = f.Close()
		t.Fatal(e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(s.root, "manifests", id+".json")
	if e = os.WriteFile(path, good, 0600); e != nil {
		t.Fatal(e)
	}
	raw, proof, e := s.loadManifestProof260(id, sum, nil)
	if e != nil || proof || sha256.Sum256(raw) != sum {
		t.Fatal("valid UUID fallback", proof, e)
	}
	if _, e = s.readVerifiedManifest(id, sum); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(path, []byte("{}"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = s.readVerifiedManifest(id, sum); !errors.Is(e, errManifestUnavailable) {
		t.Fatal("fallback bypassed SHA", e)
	}
}
