package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type ma27Fixture struct {
	name    string
	n, size int
	shared  bool
}

var ma27Shapes = []ma27Fixture{{"tiny", 8, 488, false}, {"catalog", 256, 768, false}, {"shared", 96, 256 << 10, true}, {"distinct", 96, 256 << 10, false}, {"large", 24, 768 << 10, true}}

func ma27Put(s *Store, bucket, key string, body []byte) error {
	defer s.beginOp()()
	if e := s.HeadBucket(bucket); e != nil {
		return e
	}
	ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
	if e != nil {
		return e
	}
	_, e = s.commitIngested(bucket, key, ing, "application/octet-stream", nil, putCondition{})
	return e
}
func ma27Body(n int, seed uint64) []byte {
	b := make([]byte, n)
	x := seed + 47
	for i := range b {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		b[i] = byte(x)
		if i%160 < 64 {
			b[i] = byte(i % 53)
		}
	}
	return b
}

const ma27Base = "10000000-0000-7000-8000-000000000001"
const ma27Target = "10000000-0000-7000-8000-000000000002"

func ma27Publish(t testing.TB, s *Store, id string) {
	t.Helper()
	entries, e := s.captureSnapshotEntries("data", "")
	if e != nil {
		t.Fatal(e)
	}
	d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Unix(1770000000, 0).UTC(), SourceBucket: "data", Entries: entries}
	if e = s.publishSnapshot(d); e != nil {
		t.Fatal(e)
	}
}
func ma27Seed(t testing.TB, root string, f ma27Fixture) {
	t.Helper()
	s, e := OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("data"); e != nil {
		t.Fatal(e)
	}
	for i := range f.n {
		seed := i
		if f.shared {
			seed = i % 4
		}
		if e = ma27Put(s, "data", fmt.Sprintf("project/build-%04d/archive", i), ma27Body(f.size, uint64(seed))); e != nil {
			t.Fatal(e)
		}
	}
	ma27Publish(t, s, ma27Base)
	key := "project/build-0000/archive"
	if e = ma27Put(s, "data", key, ma27Body(f.size, 8927)); e != nil {
		t.Fatal(e)
	}
	if e = ma27Put(s, "data", "project/new/archive", ma27Body(f.size, 426)); e != nil {
		t.Fatal(e)
	}
	ma27Publish(t, s, ma27Target)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
}
func TestMA27MakeFixtures(t *testing.T) {
	dir := os.Getenv("MA27_GENERATE")
	if dir == "" {
		t.Skip("provide a fresh explicit fixture output directory")
	}
	if e := os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	for _, f := range ma27Shapes {
		ma27Seed(t, filepath.Join(dir, f.name), f)
	}
}
func ma27Open(t testing.TB, f ma27Fixture) *Store {
	t.Helper()
	root := os.Getenv("MA27_FIXTURES")
	if root == "" {
		root = t.TempDir()
		ma27Seed(t, filepath.Join(root, f.name), f)
	}
	s, e := OpenStoreShared(filepath.Join(root, f.name))
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestMA27Wire(t *testing.T) {
	for _, f := range ma27Shapes {
		t.Run(f.name, func(t *testing.T) {
			s := ma27Open(t, f)
			for _, compress := range []bool{false, true} {
				for _, mode := range []string{"full", "delta", "changes"} {
					var buf bytes.Buffer
					var st BundleStats
					var e error
					switch mode {
					case "full":
						st, e = s.exportBundle(ma27Target, &buf, compress)
					case "delta":
						st, e = s.exportDelta(ma27Base, ma27Target, &buf, compress)
					case "changes":
						st, e = s.exportDeltaMode(ma27Base, ma27Target, &buf, compress, true)
					}
					if e != nil {
						t.Fatal(e)
					}
					x := buf.Bytes()
					if int64(len(x)) != st.BundleBytes || sha256.Sum256(x[:len(x)-32]) != [32]byte(x[len(x)-32:]) {
						t.Fatal("inexact size or wire digest")
					}
					if mode == "full" {
						check, e := readBundle(bytes.NewReader(x), bundleSink{})
						if e != nil || check.UniqueChunks != st.UniqueChunks || check.UniqueLogicalBytes != st.UniqueLogicalBytes {
							t.Fatalf("native read mismatch %v: %v", check, e)
						}
					}
					fmt.Printf("WIRE %s %s %t %d %x %d %d %d\n", f.name, mode, compress, len(x), sha256.Sum256(x), st.ChunkOccurrences, st.UniqueChunks, st.StoredPayloadBytes)
				}
			}
		})
	}
}
func BenchmarkMA27Native(b *testing.B) {
	for _, f := range ma27Shapes {
		b.Run(f.name, func(b *testing.B) {
			s := ma27Open(b, f)
			for _, mode := range []string{"plan", "full", "full-compressed", "changes", "atomic"} {
				if mode == "full-compressed" && f.name == "distinct" {
					continue
				}
				b.Run(mode, func(b *testing.B) {
					out := filepath.Join(b.TempDir(), "out.zs3b")
					b.ReportAllocs()
					var st BundleStats
					var e error
					for b.Loop() {
						switch mode {
						case "plan":
							_, e = s.planBundleSnapshot(ma27Target)
						case "full", "full-compressed":
							st, e = s.exportBundle(ma27Target, io.Discard, mode == "full-compressed")
						case "changes":
							st, e = s.exportDeltaMode(ma27Base, ma27Target, io.Discard, false, true)
						case "atomic":
							st, e = s.exportBundleToPath(ma27Target, out, false)
						}
						if e != nil {
							b.Fatal(e)
						}
					}
					if st.BundleBytes > 0 {
						b.SetBytes(st.BundleBytes)
						b.ReportMetric(float64(st.ChunkOccurrences), "occurrences")
						b.ReportMetric(float64(st.UniqueChunks), "unique")
					}
				})
			}
		})
	}
}
func ma27Sample(n, u int) []bundleChunkDesc {
	ref := make([]bundleChunkDesc, u)
	for i := range ref {
		ref[i] = bundleChunkDesc{sha: sha256.Sum256([]byte(fmt.Sprint(i))), length: uint32(1 + i%8192)}
	}
	out := make([]bundleChunkDesc, n)
	var x uint64 = 17
	for i := range out {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		if u == n {
			out[i] = ref[(i*23)%n]
		} else {
			out[i] = ref[x%uint64(u)]
		}
	}
	return out
}

// map-first and sampled alternatives intentionally stay in research until the
// native streaming planner has measured density and retained accounting.
func ma27PlanProbe(ds []bundleChunkDesc, arm string) ([]bundleChunkDesc, error) {
	if arm == "stock" {
		return planBundleChunks(slices.Clone(ds))
	}
	if arm == "adaptive" {
		seen := make(map[[32]byte]struct{})
		for _, x := range ds[:min(4096, len(ds))] {
			seen[x.sha] = struct{}{}
		}
		if len(seen)*2 >= min(4096, len(ds)) {
			return planBundleChunks(slices.Clone(ds))
		}
	}
	m := make(map[[32]byte]uint32)
	for _, x := range ds {
		if n, ok := m[x.sha]; ok && n != x.length {
			return planBundleChunks(slices.Clone(ds))
		}
		m[x.sha] = x.length
	}
	out := make([]bundleChunkDesc, 0, len(m))
	for k, n := range m {
		out = append(out, bundleChunkDesc{sha: k, length: n})
	}
	return planBundleChunks(out)
}
func TestMA27ChunkPlanner(t *testing.T) {
	for _, n := range []int{64, 4096, 131072} {
		for _, u := range []int{min(n, 16), min(n, 8192), n} {
			x := ma27Sample(n, u)
			want, e := ma27PlanProbe(x, "stock")
			if e != nil {
				t.Fatal(e)
			}
			for _, arm := range []string{"hash", "adaptive"} {
				got, e := ma27PlanProbe(x, arm)
				if e != nil || !slices.Equal(want, got) {
					t.Fatal(n, u, arm, e)
				}
			}
		}
	}
}
func BenchmarkMA27Planner(b *testing.B) {
	for _, n := range []int{4096, 65536, 262144} {
		for _, u := range []int{128, n / 4, n} {
			b.Run(fmt.Sprintf("%d-%d", n, u), func(b *testing.B) {
				d := ma27Sample(n, u)
				for _, arm := range []string{"stock", "hash", "adaptive"} {
					b.Run(arm, func(b *testing.B) {
						b.ReportAllocs()
						for b.Loop() {
							if _, e := ma27PlanProbe(d, arm); e != nil {
								b.Fatal(e)
							}
						}
					})
				}
			})
		}
	}
}
