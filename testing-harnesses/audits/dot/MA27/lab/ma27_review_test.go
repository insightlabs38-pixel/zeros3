package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func ma27CursorFixture(t testing.TB, n int) (string, journalCursor, journalCursor) {
	t.Helper()
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
	root := t.TempDir()
	s, e := OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	for i := range n / 2 {
		if e = s.CreateBucket(fmt.Sprintf("bucket-%06d", i)); e != nil {
			t.Fatal(e)
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	prior, e := readJournalCursor(root, nil)
	if e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	for i := n / 2; i < n; i++ {
		if e = s.CreateBucket(fmt.Sprintf("bucket-%06d", i)); e != nil {
			t.Fatal(e)
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	end, e := readJournalCursor(root, nil)
	if e != nil {
		t.Fatal(e)
	}
	return root, prior, end
}
func TestMA27Cursor(t *testing.T) {
	root, half, full := ma27CursorFixture(t, 256)
	for _, prior := range []*journalCursor{nil, &half, &full} {
		got, e := readJournalCursor(root, prior)
		if e != nil || got != full {
			t.Fatalf("cursor mismatch %+v: %v", got, e)
		}
	}
	if half.Sequence != 128 || full.Sequence != 256 || half.Offset >= full.Offset || half.Digest == full.Digest {
		t.Fatal("healthy append did not extend cursor")
	}
}
func BenchmarkMA27Cursor(b *testing.B) {
	for _, n := range []int{64, 512, 4096} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			root, half, full := ma27CursorFixture(b, n)
			for _, x := range []struct {
				name   string
				cursor *journalCursor
			}{{"none", nil}, {"current", &full}, {"half", &half}} {
				b.Run(x.name, func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						got, e := readJournalCursor(root, x.cursor)
						if e != nil || got != full {
							b.Fatal("inexact native cursor", e)
						}
					}
				})
			}
		})
	}
}
func BenchmarkMA27Atomic(b *testing.B) {
	for _, n := range []int{512, 96 << 10, 4 << 20} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			input := bytes.Repeat([]byte("abcd"), n/4)
			path := filepath.Join(b.TempDir(), "one.zs3b")
			b.ReportAllocs()
			b.SetBytes(int64(n))
			for b.Loop() {
				_, e := writeBundleAtomic(path, ".bench-*.tmp", func(w io.Writer) (BundleStats, error) {
					for i := 0; i < len(input); i += 4096 {
						if _, e := w.Write(input[i:min(len(input), i+4096)]); e != nil {
							return BundleStats{}, e
						}
					}
					return BundleStats{}, nil
				})
				if e != nil {
					b.Fatal(e)
				}
			}
			data, e := os.ReadFile(path)
			if e != nil || !bytes.Equal(data, input) {
				b.Fatal("atomic bytes", e)
			}
		})
	}
}
func TestMA27LegacyCopy(t *testing.T) {
	root := t.TempDir()
	s, e := OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("data"); e != nil {
		t.Fatal(e)
	}
	expected := ma27Body(310012, 42)
	want := sha256.Sum256(expected)
	for i := range 12 {
		if e = ma27Put(s, "data", fmt.Sprintf("copy/%03d", i), expected); e != nil {
			t.Fatal(e)
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	base := filepath.Join(t.TempDir(), "verified")
	if e = copyLegacyStore(root, base); e != nil {
		t.Fatal(e)
	}
	dst, e := OpenStoreShared(filepath.Join(base, "store"))
	if e != nil {
		t.Fatal(e)
	}
	defer dst.Close()
	for i := range 12 {
		o, e := dst.objFind("data", fmt.Sprintf("copy/%03d", i))
		if e != nil || o == nil {
			t.Fatal("missing object", e)
		}
		m, data, e := dst.readManifestSHA(o.manifestUUID, o.manifestSHA256)
		if e != nil || sha256.Sum256(data) != o.manifestSHA256 {
			t.Fatal("manifest proof", e)
		}
		h := sha256.New()
		for _, c := range m.Chunks {
			ch, e := decodeHexSHA256(c.SHA256)
			if e != nil {
				t.Fatal(e)
			}
			body, _, e := dst.casReadOrVirtual(ch)
			if e != nil {
				t.Fatal(e)
			}
			h.Write(body)
		}
		if m.TotalLength != int64(len(expected)) || m.ObjectSHA256 != hex.EncodeToString(want[:]) || !bytes.Equal(h.Sum(nil), want[:]) {
			t.Fatal("legacy copy didn't preserve object")
		}
	}
}

func ma27DenseFixture(t testing.TB, root string, skew bool) {
	t.Helper()
	s, e := OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("data"); e != nil {
		t.Fatal(e)
	}
	for i := range 12 {
		if e = ma27Put(s, "data", fmt.Sprintf("src/%03d", i), ma27Body(2<<20, uint64(i+500))); e != nil {
			t.Fatal(e)
		}
	}
	for i := range 384 {
		j := i % 3
		if skew && i >= 192 {
			j = i % 12
		}
		req := CopyObjectRequest{SrcBucket: "data", SrcKey: fmt.Sprintf("src/%03d", j), DstBucket: "data", DstKey: fmt.Sprintf("copies/artifact-%05d", i)}
		if _, _, e = s.CopyObject(req); e != nil {
			t.Fatal(e)
		}
	}
	ma27Publish(t, s, ma27Target)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
}
func TestMA27MakeDense(t *testing.T) {
	root := os.Getenv("MA27_DENSE_GENERATE")
	if root == "" {
		t.Skip("set explicit fixture destination")
	}
	if e := os.Mkdir(root, 0700); e != nil {
		t.Fatal(e)
	}
	for _, x := range []struct {
		name string
		skew bool
	}{{"dense", false}, {"mixed", true}} {
		ma27DenseFixture(t, filepath.Join(root, x.name), x.skew)
	}
}
func ma27OpenDense(t testing.TB, name string) *Store {
	t.Helper()
	root := os.Getenv("MA27_DENSE")
	if root == "" {
		root = t.TempDir()
		ma27DenseFixture(t, filepath.Join(root, name), name == "mixed")
	}
	s, e := OpenStoreShared(filepath.Join(root, name))
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.Close() })
	return s
}
func TestMA27DenseWire(t *testing.T) {
	for _, arm := range []string{"dense", "mixed"} {
		t.Run(arm, func(t *testing.T) {
			s := ma27OpenDense(t, arm)
			p, e := s.planBundleSnapshot(ma27Target)
			if e != nil {
				t.Fatal(e)
			}
			if p.occurrences < 4096 || len(p.plan) >= int(p.occurrences)/4 {
				t.Fatalf("fixture missed intended candidate: %d occurrences, %d unique", p.occurrences, len(p.plan))
			}
			h := sha256.New()
			st, e := s.exportBundle(ma27Target, h, false)
			if e != nil {
				t.Fatal(e)
			}
			fmt.Printf("DENSE %s %x %d %d %d\n", arm, h.Sum(nil), st.BundleBytes, p.occurrences, len(p.plan))
		})
	}
}
func BenchmarkMA27Dense(b *testing.B) {
	for _, arm := range []string{"dense", "mixed"} {
		b.Run(arm, func(b *testing.B) {
			s := ma27OpenDense(b, arm)
			for _, mode := range []string{"plan", "full"} {
				b.Run(mode, func(b *testing.B) {
					b.ReportAllocs()
					var st BundleStats
					var p bundleSnapshotPlan
					var e error
					for b.Loop() {
						if mode == "plan" {
							p, e = s.planBundleSnapshot(ma27Target)
						} else {
							st, e = s.exportBundle(ma27Target, io.Discard, false)
						}
						if e != nil {
							b.Fatal(e)
						}
					}
					if mode == "plan" {
						b.ReportMetric(float64(p.occurrences), "occurrences")
						b.ReportMetric(float64(len(p.plan)), "unique")
					} else {
						b.ReportMetric(float64(st.ChunkOccurrences), "occurrences")
						b.ReportMetric(float64(st.UniqueChunks), "unique")
					}
				})
			}
		})
	}
}
