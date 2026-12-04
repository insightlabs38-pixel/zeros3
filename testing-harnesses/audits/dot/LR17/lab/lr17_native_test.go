package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type lr17NativeShape struct {
	label      string
	n, u, size int
}

var lr17NativeShapes = []lr17NativeShape{
	{"few", 80, 8, 640 << 10},
	{"medium", 512, 12, 2 << 20},
	{"deep", 896, 24, 2 << 20},
}

func lr17NativeFixture(t testing.TB, root string, c lr17NativeShape) {
	t.Helper()
	s, e := OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("data"); e != nil {
		t.Fatal(e)
	}
	for i := range c.u {
		if e = ma27Put(s, "data", fmt.Sprintf("source/%03d", i), ma27Body(c.size, uint64(i+1187))); e != nil {
			t.Fatal(e)
		}
	}
	for i := range c.n {
		req := CopyObjectRequest{SrcBucket: "data", SrcKey: fmt.Sprintf("source/%03d", (i*17+i/7)%c.u), DstBucket: "data", DstKey: fmt.Sprintf("clones/collection-%02d/item-%05d", i%11, i)}
		if _, _, e = s.CopyObject(req); e != nil {
			t.Fatal(e)
		}
	}
	ma27Publish(t, s, ma27Target)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
}
func TestLR17MakeNative(t *testing.T) {
	dir := os.Getenv("LR17_NATIVE_GENERATE")
	if dir == "" {
		t.Skip("explicit fixture output directory required")
	}
	if e := os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	for _, c := range lr17NativeShapes {
		lr17NativeFixture(t, filepath.Join(dir, c.label), c)
	}
}
func lr17Open(t testing.TB, c lr17NativeShape) *Store {
	t.Helper()
	root := os.Getenv("LR17_NATIVE")
	if root == "" {
		root = t.TempDir()
		lr17NativeFixture(t, filepath.Join(root, c.label), c)
	}
	s, e := OpenStoreShared(filepath.Join(root, c.label))
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.Close() })
	return s
}
func TestLR17Native(t *testing.T) {
	for _, c := range lr17NativeShapes {
		t.Run(c.label, func(t *testing.T) {
			s := lr17Open(t, c)
			p, e := s.planBundleSnapshot(ma27Target)
			if e != nil {
				t.Fatal(e)
			}
			if c.label != "few" && p.occurrences < 8192 {
				t.Fatalf("no native threshold reach: %d", p.occurrences)
			}
			h := sha256.New()
			st, e := s.exportBundle(ma27Target, h, false)
			if e != nil {
				t.Fatal(e)
			}
			if p.occurrences != st.ChunkOccurrences || int64(len(p.plan)) != st.UniqueChunks {
				t.Fatal("receipt accounting")
			}
			fmt.Printf("LR17N %s %x %x %d %d %d\n", c.label, h.Sum(nil), lr17Digest(p.plan), st.BundleBytes, st.ChunkOccurrences, st.UniqueChunks)
		})
	}
}
func BenchmarkLR17Native(b *testing.B) {
	for _, c := range lr17NativeShapes {
		b.Run(c.label, func(b *testing.B) {
			s := lr17Open(b, c)
			for _, mode := range []string{"plan", "full"} {
				b.Run(mode, func(b *testing.B) {
					b.ReportAllocs()
					var e error
					var p bundleSnapshotPlan
					var st BundleStats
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

func BenchmarkLR17NativeBreakdown(b *testing.B) {
	for _, c := range lr17NativeShapes[1:] {
		b.Run(c.label, func(b *testing.B) {
			s := lr17Open(b, c)
			desc, _, e := s.readSnapshotFrame(ma27Target)
			if e != nil {
				b.Fatal(e)
			}
			refs, e := bundleManifestRefs(desc)
			if e != nil {
				b.Fatal(e)
			}
			var owned []bundleChunkDesc
			for _, r := range refs {
				_, m, e := s.readBundleManifest(r)
				if e != nil {
					b.Fatal(e)
				}
				owned, e = appendManifestChunks(owned, m)
				if e != nil {
					b.Fatal(e)
				}
			}
			for _, a := range []string{"manifest-read-validate", "stock-sort", "guard-sort"} {
				b.Run(a, func(b *testing.B) {
					scratch := make([]bundleChunkDesc, len(owned))
					b.ReportAllocs()
					for b.Loop() {
						switch a {
						case "manifest-read-validate":
							for _, r := range refs {
								if _, _, e = s.readBundleManifest(r); e != nil {
									b.Fatal(e)
								}
							}
						default:
							b.StopTimer()
							copy(scratch, owned)
							b.StartTimer()
							if a == "stock-sort" {
								if _, e := planBundleChunks(scratch); e != nil {
									b.Fatal(e)
								}
							}
							if a == "guard-sort" {
								lr17Guard(scratch)
								if _, e := lr17Compact(scratch); e != nil {
									b.Fatal(e)
								}
							}
						}
					}
					b.ReportMetric(float64(len(owned)), "occurrences")
				})
			}
		})
	}
}
