package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type ma28Job struct {
	name, mode string
	compress   bool
}

var ma28Jobs = []ma28Job{
	{"empty", "full", false}, {"tiny", "full", false}, {"catalog", "full", false}, {"shared", "full", false}, {"shared", "full", true},
	{"distinct", "full", false}, {"wide", "full", false}, {"catalog", "delta", false}, {"catalog", "changes", false}, {"catalog", "same", false},
	{"shared", "changes", true},
}

func ma28Path(root string, j ma28Job) string {
	return filepath.Join(root, fmt.Sprintf("%s-%s-%t", j.name, j.mode, j.compress))
}
func ma28Source(t testing.TB, label string) *Store {
	t.Helper()
	if label == "wide" {
		s, e := OpenStoreShared(os.Getenv("MA28_WIDE_STORE"))
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { s.Close() })
		return s
	}
	if label == "empty" {
		root := filepath.Join(os.Getenv("MA28_WIRES"), "empty-store")
		s, e := OpenStoreShared(root)
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { s.Close() })
		return s
	}
	for _, f := range ma27Shapes {
		if f.name == label {
			return ma27Open(t, f)
		}
	}
	t.Fatalf("unknown fixture %s", label)
	return nil
}
func TestMA28MakeWire(t *testing.T) {
	root := os.Getenv("MA28_WIRES")
	if os.Getenv("MA28_GENERATE") != "yes" || root == "" {
		t.Skip("explicit wire output directory required")
	}
	if e := os.Mkdir(root, 0700); e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(filepath.Join(root, "empty-store"))
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("data"); e != nil {
		t.Fatal(e)
	}
	ma27Publish(t, s, ma27Target)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	for _, j := range ma28Jobs {
		t.Run(j.name+"/"+j.mode, func(t *testing.T) {
			src := ma28Source(t, j.name)
			p := ma28Path(root, j)
			f, e := os.Create(p)
			if e != nil {
				t.Fatal(e)
			}
			switch j.mode {
			case "full":
				_, e = src.exportBundle(ma27Target, f, j.compress)
			case "delta":
				_, e = src.exportDelta(ma27Base, ma27Target, f, j.compress)
			case "changes":
				_, e = src.exportDeltaMode(ma27Base, ma27Target, f, j.compress, true)
			case "same":
				_, e = src.exportDeltaMode(ma27Target, ma27Target, f, j.compress, true)
			}
			c := f.Close()
			if e != nil || c != nil {
				t.Fatal(e, c)
			}
		})
	}
	// The full base is used to seed the true destination used by delta imports.
	s = ma28Source(t, "catalog")
	if _, e = s.exportBundleToPath(ma27Base, filepath.Join(root, "catalog-base"), false); e != nil {
		t.Fatal(e)
	}
}

type ma28ShortReader struct {
	r io.Reader
	n int
}

func (r *ma28ShortReader) Read(p []byte) (int, error) {
	r.n++
	return r.r.Read(p[:min(len(p), 29+(r.n*1907)%30011)])
}
func ma28Verify(r io.Reader, src *Store, j ma28Job, capture bool) (BundleStats, [32]byte, error) {
	var bs bundleSink
	var ds deltaSink
	var digest [32]byte
	h := sha256.New()
	if capture {
		bs.descriptor = func(d snapshotDescriptorV1, f []byte) error { h.Write([]byte(d.SnapshotID)); h.Write(f); return nil }
		bs.manifest = func(id string, data []byte) error { h.Write([]byte(id)); h.Write(data); return nil }
		bs.chunk = func(s [32]byte, data []byte) error { h.Write(s[:]); h.Write(data); return nil }
		ds.descriptor, ds.manifest, ds.chunk = bs.descriptor, bs.manifest, bs.chunk
	}
	var st BundleStats
	var e error
	if j.mode == "full" {
		st, e = readBundle(r, bs)
	} else {
		ds.baseManifest = src.readBundleManifest
		ds.baseRef = func(sum [32]byte, n uint32) error {
			if capture {
				var b [4]byte
				binary.BigEndian.PutUint32(b[:], n)
				h.Write(sum[:])
				h.Write(b[:])
			}
			return src.checkBaseRef(sum, n)
		}
		st, e = readDeltaBundleWithBase(r, src.resolveDeltaBase, ds)
	}
	h.Sum(digest[:0])
	return st, digest, e
}
func TestMA28ReadExact(t *testing.T) {
	root := os.Getenv("MA28_WIRES")
	if root == "" {
		t.Skip("use fixed wire files")
	}
	for _, j := range ma28Jobs {
		t.Run(fmt.Sprintf("%s/%s/%t", j.name, j.mode, j.compress), func(t *testing.T) {
			f, e := os.Open(ma28Path(root, j))
			if e != nil {
				t.Fatal(e)
			}
			defer f.Close()
			src := ma28Source(t, j.name)
			a, ha, e := ma28Verify(f, src, j, true)
			if e != nil {
				t.Fatal(e)
			}
			st, e := f.Stat()
			if e != nil || st.Size() != a.BundleBytes {
				t.Fatal("size receipt", e)
			}
			if _, e = f.Seek(0, io.SeekStart); e != nil {
				t.Fatal(e)
			}
			b, hb, e := ma28Verify(&ma28ShortReader{r: f}, src, j, true)
			if e != nil || a != b || ha != hb {
				t.Fatal("short reads differ", e)
			}
			enc, e := json.Marshal(a)
			if e != nil {
				t.Fatal(e)
			}
			fmt.Printf("READ %s %s %t %x %x %d %d\n", j.name, j.mode, j.compress, sha256.Sum256(enc), ha, a.BundleBytes, a.UniqueChunks)
		})
	}
}
func BenchmarkMA28Verify(b *testing.B) {
	root := os.Getenv("MA28_WIRES")
	if root == "" {
		b.Skip("use fixed wire files")
	}
	for _, j := range ma28Jobs {
		b.Run(fmt.Sprintf("%s/%s/%t", j.name, j.mode, j.compress), func(b *testing.B) {
			f, e := os.Open(ma28Path(root, j))
			if e != nil {
				b.Fatal(e)
			}
			defer f.Close()
			src := ma28Source(b, j.name)
			size, e := f.Stat()
			if e != nil {
				b.Fatal(e)
			}
			b.ReportAllocs()
			b.SetBytes(size.Size())
			for b.Loop() {
				if _, e = f.Seek(0, io.SeekStart); e != nil {
					b.Fatal(e)
				}
				if _, _, e := ma28Verify(f, src, j, false); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
func ma28Apply(t testing.TB, s *Store, path string, delta bool) BundleImportResult {
	t.Helper()
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	var a BundleImportResult
	if delta {
		a, e = s.importDeltaBundle(f)
	} else {
		a, e = s.importBundle(f)
	}
	if e != nil {
		t.Fatal(e)
	}
	return a
}
func TestMA28ImportExact(t *testing.T) {
	root := os.Getenv("MA28_WIRES")
	if root == "" {
		t.Skip("use fixed wire files")
	}
	for _, delta := range []bool{false, true} {
		store, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		defer store.Close()
		j := ma28Job{"catalog", "full", false}
		if delta {
			ma28Apply(t, store, filepath.Join(root, "catalog-base"), false)
			j.mode = "changes"
		}
		a := ma28Apply(t, store, ma28Path(root, j), delta)
		b := ma28Apply(t, store, ma28Path(root, j), delta)
		if a.SnapshotReused || !b.SnapshotReused || b.ManifestsImported != 0 || b.ChunksImported != 0 || a.SnapshotID != b.SnapshotID || a.Objects != b.Objects {
			t.Fatal(a, b)
		}
		_, frame, e := store.readSnapshotFrame(ma27Target)
		if e != nil {
			t.Fatal(e)
		}
		src := ma28Source(t, "catalog")
		_, origin, e := src.readSnapshotFrame(ma27Target)
		if e != nil || !bytes.Equal(frame, origin) {
			t.Fatal("published frames differ", e)
		}
		x, _ := json.Marshal(a)
		y, _ := json.Marshal(b)
		fmt.Printf("IMPORT %t %x %x %x\n", delta, sha256.Sum256(x), sha256.Sum256(y), sha256.Sum256(frame))
	}
}
func BenchmarkMA28Reimport(b *testing.B) {
	root := os.Getenv("MA28_WIRES")
	if root == "" {
		b.Skip("use fixed wire files")
	}
	for _, label := range []string{"catalog", "shared", "wide"} {
		b.Run(label, func(b *testing.B) {
			s, e := OpenStore(b.TempDir())
			if e != nil {
				b.Fatal(e)
			}
			defer s.Close()
			p := ma28Path(root, ma28Job{label, "full", false})
			ma28Apply(b, s, p, false)
			b.ReportAllocs()
			for b.Loop() {
				r := ma28Apply(b, s, p, false)
				if !r.SnapshotReused || r.ManifestsImported != 0 {
					b.Fatal(r)
				}
			}
		})
	}
}
