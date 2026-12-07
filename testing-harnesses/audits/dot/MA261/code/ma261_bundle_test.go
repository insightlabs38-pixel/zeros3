package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestMA261BundleManifestReadPanel(t *testing.T) {
	for _, kind := range []string{"json", "binary"} {
		s, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		s.writeBinaryManifests = kind == "binary"
		for _, n := range []int{1, 32, 512, 16384} {
			var refs []chunkRef
			for i := range n {
				refs = append(refs, chunkRef{SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprint(i)))), Length: 8})
			}
			m := buildManifestV1FromRefs(refs, int64(n*8), sha256.Sum256([]byte("bundle body")), "0123456789abcdef0123456789abcdef", "application/octet-stream", nil)
			id, sha, e := s.publishManifest(m)
			if e != nil {
				t.Fatal(e)
			}
			k := bundleManifestRef{uuid: id, sha: sha}
			want, v, e := s.readBundleManifest(k)
			if e != nil {
				t.Fatal(kind, n, e)
			}
			_, proven, e := s.loadManifestProof260(id, sha, nil)
			if e != nil {
				t.Fatal(e)
			}
			count := 48
			if n > 1024 {
				count = 8
			}
			for rep := range 7 {
				for j := range 4 {
					mode := (rep + j) % 4
					runtime.GC()
					var x, y runtime.MemStats
					runtime.ReadMemStats(&x)
					start := time.Now()
					for range count {
						got, desc, e := s.readBundleManifest261(k, mode)
						if e != nil || !bytes.Equal(got, want) || !reflect.DeepEqual(desc, v) {
							t.Fatal(kind, n, mode, e)
						}
					}
					ns := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&y)
					fmt.Printf("MA261 %s %d %v %d %d %d %d %d\n", kind, n, proven, rep, mode, count, y.TotalAlloc-x.TotalAlloc, ns)
				}
			}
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
	id := "00000000-0000-7000-8000-000000000123"
	p := filepath.Join(s.root, "manifests", id+".json")
	k := bundleManifestRef{uuid: id, sha: sha256.Sum256([]byte("unused"))}
	for _, raw := range [][]byte{[]byte("{"), []byte("{}")} {
		if e = os.WriteFile(p, raw, 0600); e != nil {
			t.Fatal(e)
		}
		a, m, ref := s.readBundleManifest(k)
		for mode := range 4 {
			b, n, other := s.readBundleManifest261(k, mode)
			if ref == nil || other == nil || ref.Error() != other.Error() || !bytes.Equal(a, b) || !reflect.DeepEqual(m, n) {
				t.Fatal(mode, ref, other)
			}
		}
	}
}
