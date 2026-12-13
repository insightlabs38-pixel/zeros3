package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func ma2687Store(b testing.TB, packed bool) (*Store, []bundleManifestRef) {
	b.Helper()
	st, err := OpenStore(b.TempDir())
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { st.Close() })
	if err = st.CreateBucket("b"); err != nil {
		b.Fatal(err)
	}
	f, err := os.Open(os.Getenv("MA2687_CURL"))
	if err != nil {
		b.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		b.Fatal(err)
	}
	defer z.Close()
	tr := tar.NewReader(z)
	for i := 0; i < 420; {
		h, err := tr.Next()
		if err != nil {
			b.Fatal(err)
		}
		if h.Typeflag != tar.TypeReg || h.Size <= 0 || h.Size > 64<<10 {
			continue
		}
		data, err := io.ReadAll(tr)
		if err != nil {
			b.Fatal(err)
		}
		if _, err = st.PutObject("b", h.Name, data, "application/octet-stream", nil); err != nil {
			b.Fatal(err)
		}
		i++
	}
	records, err := st.captureSnapshotEntries("b", "")
	if err != nil {
		b.Fatal(err)
	}
	refs, err := bundleManifestRefs(snapshotDescriptorV1{Entries: records})
	if err != nil {
		b.Fatal(err)
	}
	n := 0
	for _, r := range refs {
		data, digestProven, err := st.loadManifestBytesV(r.uuid, r.sha, nil)
		if err != nil || sha256.Sum256(data) != r.sha {
			b.Fatal(r.uuid, err)
		}
		if digestProven {
			n++
		}
		// Produce a real loose-only lane without changing bytes or pack lookup:
		// use an empty independent store for the loose fixture below.
	}
	if packed {
		if n != len(refs) {
			b.Fatalf("packed=%d total=%d", n, len(refs))
		}
		return st, refs
	}
	dest, err := OpenStore(b.TempDir())
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { dest.Close() })
	for _, r := range refs {
		d, err := st.loadManifestBytes(r.uuid, r.sha)
		if err != nil {
			b.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(dest.root, "manifests", r.uuid+".json"), d, 0600); err != nil {
			b.Fatal(err)
		}
	}
	return dest, refs
}

func TestMA2687StoredManifestVerificationExact(t *testing.T) {
	for _, lane := range []struct {
		name   string
		packed bool
	}{{"packed", true}, {"loose", false}} {
		t.Run(lane.name, func(t *testing.T) {
			st, refs := ma2687Store(t, lane.packed)
			for _, r := range refs {
				a, am, ae := st.ma2687StockReadBundleManifest(r)
				b, bm, be := st.readBundleManifest(r)
				if ae != nil || be != nil || !bytes.Equal(a, b) || !reflect.DeepEqual(am, bm) {
					t.Fatal(r.uuid, ae, be)
				}
			}
			r := refs[len(refs)/2]
			_, proof, e := st.loadManifestBytesV(r.uuid, r.sha, nil)
			if e != nil || proof != lane.packed {
				t.Fatal(proof, e)
			}
			if !lane.packed {
				r.sha[0] ^= 1 // store-owned loose record still parses; wrong identity must be rejected
				_, _, ae := st.ma2687StockReadBundleManifest(r)
				_, _, be := st.readBundleManifest(r)
				if ae == nil || be == nil || ae.Error() != be.Error() {
					t.Fatal(ae, be)
				}
			}
			t.Logf("MA2687 %s %d exact stored records", lane.name, len(refs))
		})
	}
}

var ma2687Manifest manifestV1

func BenchmarkMA2687StoredManifestVerification(b *testing.B) {
	for _, lane := range []struct {
		name   string
		packed bool
	}{{"packed", true}, {"loose", false}} {
		st, refs := ma2687Store(b, lane.packed)
		for _, variant := range []struct {
			name string
			read func(bundleManifestRef) ([]byte, manifestV1, error)
		}{{"stock", st.ma2687StockReadBundleManifest}, {"once", st.readBundleManifest}} {
			b.Run(lane.name+"/"+variant.name, func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					for _, r := range refs {
						_, m, e := variant.read(r)
						if e != nil {
							b.Fatal(e)
						}
						ma2687Manifest = m
					}
				}
			})
		}
	}
}
