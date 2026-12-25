package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type part1134 struct {
	off, n int64
	sum    [32]byte
}

func chunk1134Geometry(exts []ftExt, lo, hi int64) int64 {
	chosen := map[[32]byte]int64{}
	for _, e := range exts {
		if e.end <= lo || e.start() >= hi || e.flags == ftInline {
			continue
		}
		if e.flags != ftWoven {
			chosen[e.sum] = e.clen
			continue
		}
		a := max(lo, e.start()) - e.start() + e.off
		z := min(hi, e.end) - e.start() + e.off
		for i, x := range e.weave.src {
			e.weave.runs(a, z, e.weave.ends[i]-x.n, x.n, func(_, _, n int64) {
				if n > 0 {
					chosen[x.sum] = x.clen
				}
			})
		}
	}
	var n int64
	for _, x := range chosen {
		n += x
	}
	return n
}
func part1134Read(t *testing.T, r *FileTreeFileReader, want []byte, p part1134) []byte {
	t.Helper()
	b := make([]byte, p.n)
	n, e := r.ReadAt(b, p.off)
	if n != len(b) || e != nil && e != io.EOF || sha256.Sum256(b) != p.sum || !bytes.Equal(b, want[p.off:p.off+p.n]) {
		t.Fatal("part exact", p.off, p.n, e)
	}
	return b
}

// Parse actual serialized root-bound test manifest against the separately
// pinned digest. Selected reads use the reconstructed part table.
func part1134Parse(t *testing.T, manifest []byte, pinned, root [32]byte) map[string][]part1134 {
	t.Helper()
	if len(manifest) < 38 || string(manifest[:6]) != "ZP1134" || sha256.Sum256(manifest) != pinned || !bytes.Equal(manifest[6:38], root[:]) {
		t.Fatal("manifest proof")
	}
	r := bytes.NewReader(manifest[38:])
	out := map[string][]part1134{}
	for r.Len() > 0 {
		n, e := binary.ReadUvarint(r)
		if e != nil || n > uint64(r.Len()) || n == 0 {
			t.Fatal("manifest filename")
		}
		name := make([]byte, int(n))
		if _, e = io.ReadFull(r, name); e != nil {
			t.Fatal(e)
		}
		count, e := binary.ReadUvarint(r)
		if e != nil || count == 0 || count > uint64(r.Len()/32) {
			t.Fatal("manifest count")
		}
		if _, dup := out[string(name)]; dup {
			t.Fatal("duplicate path")
		}
		parts := make([]part1134, 0, int(count))
		var at uint64
		for i := uint64(0); i < count; i++ {
			o, e := binary.ReadUvarint(r)
			if e != nil || o != at {
				t.Fatal("part offset")
			}
			l, e := binary.ReadUvarint(r)
			if e != nil || l == 0 || l > 1<<28 {
				t.Fatal("part length")
			}
			x := part1134{off: int64(o), n: int64(l)}
			if _, e = io.ReadFull(r, x.sum[:]); e != nil {
				t.Fatal(e)
			}
			parts = append(parts, x)
			at += l
		}
		out[string(name)] = parts
	}
	return out
}

func TestBacklogTensorParts1134(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1134_ROOT")
	for _, m := range []struct{ name, path, sum string }{{"base", "base-qkv.safetensors", "db11b2e63335e52fee44adc7058b459926296664c92a967f429db6c61aa8fed3"}, {"instruct", "instruct-qkv.safetensors", "19618577644f98fdfab8d6c2f14605f129a370927c3b1312e6f97933f1c61678"}} {
		t.Run(m.name, func(t *testing.T) {
			path := filepath.Join(root, "ckshard700-native", m.path)
			data, e := os.ReadFile(path)
			if e != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != m.sum {
				t.Fatal("real tensor source")
			}
			tensors := woven677Load(t, path)
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			full := t.TempDir()
			woven677Write(t, full, tensors, 1)
			a, e := s.CheckpointSave(full, "", 0, nil, false, false)
			if e != nil {
				t.Fatal(e)
			}
			for _, ranks := range []int{4, 8, 16} {
				t.Run(fmt.Sprint(ranks), func(t *testing.T) {
					host := t.TempDir()
					want := woven677Write(t, host, tensors, ranks)
					b, e := s.CheckpointSave(host, a.Root.Tree, 0, []string{volKeyOf(a.Root.Tree, a.Root.Gen)}, false, false)
					if e != nil {
						t.Fatal(e)
					}
					r, e := s.FileTreeOpenReader(b.Root.Tree, b.Root.Gen)
					if e != nil {
						t.Fatal(e)
					}
					defer r.Close()
					if !r.root.woven {
						t.Fatal("expected genuine native woven geometry")
					}
					if e = r.Check(); e != nil {
						t.Fatal(e)
					}
					keys := make([]string, 0, len(want))
					for k := range want {
						keys = append(keys, k)
					}
					slices.Sort(keys)
					// Prospective independent manifest binds exact current native root commitment
					// and each full file path, logical offset, length, and content hash. This
					// is a test-only pinned digest, not a native root extension.
					for _, partSize := range []int64{0, 64 << 10} {
						all := map[string][]part1134{}
						manifest := append([]byte("ZP1134"), r.root.commit[:]...)
						var bytesTotal int64
						at := time.Now()
						for _, k := range keys {
							f, e := r.Open(k)
							if e != nil {
								t.Fatal(e)
							}
							ex, e := r.st.view.extents(f.Info.Ino, 0, f.Info.Size)
							if e != nil {
								t.Fatal(e)
							}
							manifest = binary.AppendUvarint(manifest, uint64(len(k)))
							manifest = append(manifest, k...)
							parts := []part1134{}
							for _, x := range ex {
								for off := x.start(); off < x.end; {
									n := x.end - off
									if partSize > 0 {
										n = min(n, partSize)
									}
									p := part1134{off, n, sha256.Sum256(want[k][off : off+n])}
									part1134Read(t, f, want[k], p)
									parts = append(parts, p)
									off += n
								}
							}
							manifest = binary.AppendUvarint(manifest, uint64(len(parts)))
							var covered int64
							for _, p := range parts {
								if p.off != covered {
									t.Fatal("complete logical range")
								}
								covered += p.n
								manifest = binary.AppendUvarint(manifest, uint64(p.off))
								manifest = binary.AppendUvarint(manifest, uint64(p.n))
								manifest = append(manifest, p.sum[:]...)
							}
							if covered != int64(len(want[k])) {
								t.Fatal("file coverage")
							}
							bytesTotal += covered
							all[k] = parts
						}
						// Whole root+part manifest is pinned by the independent test oracle;
						// never substitute a guessed digest or rely on a server's claimed hash.
						pinned := sha256.Sum256(manifest)
						all = part1134Parse(t, bytes.Clone(manifest), pinned, r.root.commit)
						if len(all) != len(keys) {
							t.Fatal("manifest file count")
						}
						buildTime := time.Since(at)
						for _, rank := range []int{0, ranks - 1} {
							k := keys[rank]
							f, e := r.Open(k)
							if e != nil {
								t.Fatal(e)
							}
							ex, e := r.st.view.extents(f.Info.Ino, 0, f.Info.Size)
							if e != nil {
								t.Fatal(e)
							}
							var full bytes.Buffer
							for _, p := range all[k] {
								full.Write(part1134Read(t, f, want[k], p))
							}
							if !bytes.Equal(full.Bytes(), want[k]) {
								t.Fatal("full rank independent")
							}
							var stockTouch, partTouch, logical int64
							for j := 0; j < 32; j++ {
								n := min(4096, len(want[k]))
								off := int64((j * 73471) % (len(want[k]) - n + 1))
								hi := off + int64(n)
								stockTouch += chunk1134Geometry(ex, off, hi)
								reduced := []byte{}
								for _, p := range all[k] {
									if p.off+p.n <= off || p.off >= hi {
										continue
									}
									v := part1134Read(t, f, want[k], p)
									partTouch += p.n
									lo := max(off, p.off) - p.off
									end := min(hi, p.off+p.n) - p.off
									reduced = append(reduced, v[lo:end]...)
								}
								if !bytes.Equal(reduced, want[k][off:hi]) {
									t.Fatal("selected rank proof")
								}
								logical += int64(n)
							}
							// Actual baseline selected rank native restore; source is owned local
							// store. Fetched/ranges are native logical counters, not a network trace.
							var fetched, ranges int64
							if partSize == 0 {
								out := filepath.Join(t.TempDir(), "rank")
								res, e := restoreTree(context.Background(), treeRestoreConfig{Source: &treeStore{s: s}, Tree: b.Root.Tree, Gen: b.Root.Gen, Out: out, Files: func(path string) bool { return path == k }})
								if e != nil {
									t.Fatal(e)
								}
								restored, e := os.ReadFile(filepath.Join(out, k))
								if e != nil || !bytes.Equal(restored, want[k]) {
									t.Fatal("native rank restore exact", e)
								}
								fetched, ranges = res.Fetched, res.Ranges
							}
							t.Logf("tensorparts1134 model=%s ranks=%d rank=%d part_size=%d native_rank_bytes=%d parts=%d manifest_all=%d logical_all=%d root_manifest_sha=%x stock_whole_chunk_geom=%d actual_native_fetched=%d actual_native_ranges=%d small_requests_logical=%d stock_small_touch=%d part_small_touch=%d build_proof_ns=%d", m.name, ranks, rank, partSize, len(want[k]), len(all[k]), len(manifest), bytesTotal, pinned, chunk1134Geometry(ex, 0, f.Info.Size), fetched, ranges, logical, stockTouch, partTouch, buildTime.Nanoseconds())
						}
					}
				})
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("native deep", v, e)
			}
		})
	}
}
