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
	"slices"
	"testing"
)

func TestBacklogNativeDexSticky2023(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var manifest []struct {
		Version, Member, File, SHA256 string
		Bytes                         int
	}
	base := "/tmp/zs-resume/studies/2023"
	b, e := os.ReadFile(filepath.Join(base, "manifest.json"))
	must(e)
	must(json.Unmarshal(b, &manifest))
	if len(manifest) < 3 {
		t.Fatal("actual release coverage")
	}
	type ver struct {
		name       string
		body, meta []byte
		comps      [][]byte
	}
	families := map[string][]ver{}
	for _, x := range manifest {
		raw, e := os.ReadFile(x.File)
		must(e)
		if len(raw) != x.Bytes || fmt.Sprintf("%x", sha256.Sum256(raw)) != x.SHA256 {
			t.Fatal("package member identity")
		}
		f, e := repDXParse(bytes.NewReader(raw), int64(len(raw)), repDXLimits{MaxFile: 32 << 20})
		must(e)
		var comps [][]byte
		r, e := repDXEncodeAt(f, bytes.NewReader(raw), repDXStreamConfig{Auto: 12, TempDir: t.TempDir(), Cut: func(r io.ReaderAt, s []repDXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) }, Emit: func(b []byte) error { comps = append(comps, bytes.Clone(b)); return nil }})
		must(e)
		v, e := repDXDecode(r.Meta, comps)
		must(e)
		if !bytes.Equal(v, raw) {
			t.Fatal("actual native original")
		}
		families[x.Member] = append(families[x.Member], ver{x.Version, raw, r.Meta, comps})
		t.Logf("actual native name=%s bytes=%d components=%d metaSHA=%x", x.Version+"-"+x.Member, len(raw), len(comps), sha256.Sum256(r.Meta))
	}
	type ref struct {
		group  [32]byte
		off, n int
	}
	var keys []string
	for k, v := range families {
		if len(v) == 3 {
			keys = append(keys, k)
		} else {
			t.Logf("nonadjacent actual member %s versions=%d", k, len(v))
		}
	}
	slices.Sort(keys)
	if len(keys) == 0 {
		t.Fatal("no matched class history")
	}
	for _, family := range keys {
		vs := families[family]
		if len(vs) != 3 {
			t.Fatal("adjacent versions")
		}
		for _, arm := range []struct {
			name           string
			maxN, maxBytes int
			sticky         bool
		}{{"stock", 1, 0, true}, {"blind4", 4, 65536, false}, {"sticky4", 4, 65536, true}, {"sticky8", 8, 131072, true}} {
			t.Run(family+"/"+arm.name, func(t *testing.T) {
				s, e := OpenStore(t.TempDir())
				must(e)
				defer s.Close()
				objects := map[[32]byte][]byte{}
				previous := map[[32]byte]ref{}
				var cumulative int64
				for vi, v := range vs {
					refs := make([]ref, len(v.comps))
					ids := make([][32]byte, len(v.comps))
					for i, b := range v.comps {
						ids[i] = sha256.Sum256(b)
					}
					newEntries := map[[32]byte][]byte{}
					var order [][32]byte
					var pending []int
					var size int
					shared, uniqueMiss := 0, 0
					add := func(id [32]byte, b []byte) {
						if _, ok := objects[id]; ok {
							return
						}
						objects[id] = bytes.Clone(b)
						newEntries[id] = objects[id]
						order = append(order, id)
					}
					flush := func() {
						if len(pending) == 0 {
							return
						}
						var group []byte
						offsets := []int{}
						for _, i := range pending {
							offsets = append(offsets, len(group))
							group = append(group, v.comps[i]...)
						}
						id := sha256.Sum256(group)
						add(id, group)
						for j, i := range pending {
							q := ref{id, offsets[j], len(v.comps[i])}
							refs[i] = q
							if arm.sticky {
								previous[ids[i]] = q
							}
						}
						pending = nil
						size = 0
					}
					for i, b := range v.comps {
						if arm.sticky {
							if r, ok := previous[ids[i]]; ok {
								flush()
								refs[i] = r
								shared++
								continue
							}
							dup := false
							for _, j := range pending {
								if ids[j] == ids[i] {
									dup = true
									break
								}
							}
							if dup {
								flush()
								refs[i] = previous[ids[i]]
								shared++
								continue
							}
						}
						if len(pending) > 0 && (len(pending) >= arm.maxN || size+len(b) > arm.maxBytes) {
							flush()
						}
						pending = append(pending, i)
						size += len(b)
						uniqueMiss++
						if arm.maxN == 1 || len(pending) >= arm.maxN {
							flush()
						}
					}
					flush()
					var table []byte
					wholeGroups := map[[32]byte]bool{}
					var isolated, logical, whole int64
					for i, r := range refs {
						group := objects[r.group]
						if r.off < 0 || r.n < 0 || r.off+r.n > len(group) || sha256.Sum256(group[r.off:r.off+r.n]) != ids[i] {
							t.Fatal("exact member offset")
						}
						logical += int64(r.n)
						isolated += int64(len(group))
						if !wholeGroups[r.group] {
							wholeGroups[r.group] = true
							whole += int64(len(group))
						}
						if arm.name == "stock" {
							table = append(table, ids[i][:]...)
						} else if r.group == ids[i] && r.off == 0 && r.n == len(group) {
							table = append(table, 0)
							table = append(table, ids[i][:]...)
						} else {
							table = append(table, 1)
							table = append(table, ids[i][:]...)
							table = append(table, r.group[:]...)
							table = binary.AppendUvarint(table, uint64(r.off))
							table = binary.AppendUvarint(table, uint64(r.n))
						}
					}
					id := sha256.Sum256(table)
					add(id, table)
					batch := make([]compactCandidate, len(order))
					for i, id := range order {
						batch[i] = compactCandidate{sum: id, size: int64(len(newEntries[id]))}
					}
					var written int64
					if len(batch) > 0 {
						path, entries, e := s.stagePack(tierHot, batch, func(id [32]byte) ([]byte, error) {
							b, ok := newEntries[id]
							if !ok {
								return nil, io.ErrUnexpectedEOF
							}
							return b, nil
						}, nil, newCompressor(true))
						must(e)
						_, check, e := verifyPackFile(path)
						must(e)
						got := make(map[[32]byte]uint32, len(check))
						for _, rec := range check {
							got[rec.sha] = rec.logical
						}
						if len(entries) != len(check) {
							t.Fatal("staged/verified directory count")
						}
						for _, rec := range batch {
							n, ok := got[rec.sum]
							if !ok || int64(n) != rec.size {
								t.Fatalf("missing actual record %x len=%d got=%d", rec.sum, rec.size, n)
							}
						}
						t.Logf("physical records=%d requested=%d context=%d", len(check), len(batch), len(check)-len(batch))
						f, e := os.Stat(path)
						must(e)
						written = f.Size()
						must(os.Remove(path))
					}
					cumulative += written
					out, e := repDXDecodeFrom(v.meta, len(refs), func(i int) ([]byte, error) {
						r := refs[i]
						b := objects[r.group]
						if sha256.Sum256(b) != r.group {
							return nil, fmt.Errorf("group digest")
						}
						return b[r.off : r.off+r.n], nil
					})
					must(e)
					if !bytes.Equal(out, v.body) {
						t.Fatal("actual exact grouped replay")
					}
					t.Logf("family=%s mode=%s version=%d groups=%d shared=%d misses=%d packed=%d cumulative=%d directory=%d logical=%d isolated=%d whole-unique=%d", family, arm.name, vi, len(batch), shared, uniqueMiss, written, cumulative, len(table), logical, isolated, whole)
				}
			})
		}
	}
}
