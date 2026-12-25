package main

import (
	"bytes"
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

type df302part struct {
	sum  [32]byte
	n    int64
	node bool
}
type df302inventory struct {
	nodes map[[32]byte]listRef
	parts map[[32]byte]df302part
}
type df302stats struct{ nodes, rows, skipped, skippedRows, readBytes, memoBytes int64 }

func df302Rows(rows []byte, fn func(df302part) error) error {
	for ; len(rows) > 0; rows = rows[manifestBinChunk:] {
		if e := fn(df302part{[32]byte(rows[:32]), int64(binary.LittleEndian.Uint32(rows[32:])), false}); e != nil {
			return e
		}
	}
	return nil
}
func df302Load(s *Store, h *packHandles, st *df302stats) listGetter {
	get := s.listNodeStored(h)
	return func(r *listRef) ([]byte, error) {
		st.nodes++
		if h != nil && h.nodes[r.sum] != nil {
			st.memoBytes += int64(r.n)
		} else {
			st.readBytes += int64(r.n)
		}
		return get(r)
	}
}
func df302Base(s *Store, data []byte, h *packHandles) (df302inventory, df302stats, error) {
	inv := df302inventory{map[[32]byte]listRef{}, map[[32]byte]df302part{}}
	var st df302stats
	man, tail, e := decodePagedManifest(data, false, false, nil)
	if e != nil {
		return inv, st, e
	}
	add := func(p df302part) error {
		if old, ok := inv.parts[p.sum]; ok && old.n != p.n {
			return fmt.Errorf("conflicting part")
		}
		inv.parts[p.sum] = p
		return nil
	}
	var first error
	e = listWalk(&man.pages.list, 0, 0, man.pages.list.bytes, df302Load(s, h, &st), func(r *listRef, _ []byte, rows []byte, _ int64, e error) {
		if first != nil {
			return
		}
		if e != nil {
			first = e
			return
		}
		if old, ok := inv.nodes[r.sum]; ok && old != *r {
			first = fmt.Errorf("conflicting node")
			return
		}
		inv.nodes[r.sum] = *r
		first = add(df302part{r.sum, int64(r.n), true})
		if first == nil && r.level == 0 {
			st.rows += int64(len(rows) / manifestBinChunk)
			first = df302Rows(rows, add)
		}
	})
	if e != nil {
		return inv, st, e
	}
	if first != nil {
		return inv, st, first
	}
	st.rows += int64(len(tail) / manifestBinChunk)
	e = df302Rows(tail, add)
	return inv, st, e
}
func df302Diff(s *Store, base df302inventory, data []byte, h *packHandles, prune bool) ([]df302part, df302stats, error) {
	var out []df302part
	var st df302stats
	man, tail, e := decodePagedManifest(data, false, false, nil)
	if e != nil {
		return nil, st, e
	}
	seen := map[[32]byte]df302part{}
	add := func(p df302part) error {
		if old, ok := base.parts[p.sum]; ok {
			if old.n != p.n {
				return fmt.Errorf("conflicting part length")
			}
			return nil
		}
		if old, ok := seen[p.sum]; ok {
			if old.n != p.n {
				return fmt.Errorf("conflicting target part length")
			}
			return nil
		}
		seen[p.sum] = p
		out = append(out, p)
		return nil
	}
	get := df302Load(s, h, &st)
	var visit func(listRef) error
	visit = func(r listRef) error {
		if e := r.check(); e != nil {
			return e
		}
		// Comparison against a freshly verified base inventory, not target
		// availability, final repair, or content proof. Target full proof is separate.
		if prior, ok := base.nodes[r.sum]; ok && prune {
			if prior != r {
				return fmt.Errorf("nonidentical tree reference")
			}
			st.skipped++
			st.skippedRows += r.rows
			return nil
		}
		b, e := get(&r)
		if e != nil {
			return e
		}
		rows, e := parseListNode(&r, b)
		if e != nil {
			return e
		}
		if e = add(df302part{r.sum, int64(r.n), true}); e != nil {
			return e
		}
		if r.level == 0 {
			st.rows += int64(len(rows) / manifestBinChunk)
			return df302Rows(rows, add)
		}
		for ; len(rows) > 0; rows = rows[listChildRow:] {
			if e = visit(listChild(rows, r.level-1)); e != nil {
				return e
			}
		}
		return nil
	}
	if e = visit(man.pages.list); e != nil {
		return nil, st, e
	}
	st.rows += int64(len(tail) / manifestBinChunk)
	e = df302Rows(tail, add)
	return out, st, e
}
func df302Verify(t *testing.T, s *Store, ent *objectEntry, want [32]byte) {
	m, _, e := s.readManifestSHA(ent.manifestUUID, ent.manifestSHA256)
	if e != nil {
		t.Fatal(e)
	}
	r := s.newManifestReaderAt(m)
	defer r.close()
	h := sha256.New()
	n, e := io.Copy(h, io.NewSectionReader(r, 0, ent.size))
	if e != nil || n != ent.size || !bytes.Equal(h.Sum(nil), want[:]) {
		t.Fatal("whole native exact", n, e)
	}
}
func TestBacklogList302(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_302_ROOT")
	for _, c := range []struct {
		name, path string
		size       int
	}{{"cldr", "ingest84/corpus/real-cldr-crd-concat", 32 << 20}, {"elf", "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3", 128 << 20}} {
		t.Run(c.name, func(t *testing.T) {
			src, e := os.ReadFile(filepath.Join(root, c.path))
			if e != nil {
				t.Fatal(e)
			}
			body := make([]byte, c.size)
			for i := 0; i < len(body); {
				i += copy(body[i:], src)
			}
			storeDir := t.TempDir()
			s, e := OpenStore(storeDir)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			ent, e := s.appendObject(appendRequest{bucket: "b", key: "log", size: int64(len(body))}, bytes.NewReader(body))
			if e != nil {
				t.Fatal(e)
			}
			baseEnt := ent
			initial := sha256.Sum256(body)
			h := sha256.New()
			h.Write(body)
			var roots [][]byte
			grab := func(x *objectEntry) []byte {
				v, e := s.loadManifestBytes(x.manifestUUID, x.manifestSHA256)
				if e != nil || !isPagedManifest(v) {
					t.Fatal("actual paged root", e)
				}
				return v
			}
			roots = append(roots, grab(ent))
			for i := 0; i < 12; i++ {
				extra := src[i*65536 : (i+1)*65536]
				h.Write(extra)
				ent, e = s.appendObject(appendRequest{bucket: "b", key: "log", off: ent.size, size: int64(len(extra))}, bytes.NewReader(extra))
				if e != nil {
					t.Fatal(e)
				}
				roots = append(roots, grab(ent))
			}
			finalEnt := ent
			var final [32]byte
			copy(final[:], h.Sum(nil))
			// Different layout control: reverse a distinct authentic source's chunk
			// ordering through ordinary append, not a manipulated native manifest.
			other := bytes.Clone(body)
			for i, j := 0, len(other)-1; i < j; i, j = i+1, j-1 {
				other[i], other[j] = other[j], other[i]
			}
			ctrl, e := s.appendObject(appendRequest{bucket: "b", key: "control", size: int64(len(other))}, bytes.NewReader(other))
			if e != nil {
				t.Fatal(e)
			}
			control := grab(ctrl)
			ctrlHash := sha256.Sum256(other)
			s.Close()
			s, e = OpenStore(storeDir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			df302Verify(t, s, baseEnt, initial)
			df302Verify(t, s, finalEnt, final)
			df302Verify(t, s, ctrl, ctrlHash)
			for _, memo := range []bool{false, true} {
				for rep := 0; rep < 2; rep++ {
					for _, prune := range []bool{rep == 1, rep == 0} {
						var handles *packHandles
						if memo {
							handles = &packHandles{}
						}
						at := time.Now()
						inv, base, err := df302Base(s, roots[0], handles)
						baseWall := time.Since(at)
						if err != nil {
							t.Fatal(err)
						}
						var elapsed time.Duration
						var hist df302stats
						var total int
						for i, target := range roots[1:] {
							at = time.Now()
							out, st, e := df302Diff(s, inv, target, handles, prune)
							elapsed += time.Since(at)
							if e != nil {
								t.Fatal(e)
							}
							// Independent ordinary complete comparison, excluded from timed work.
							if prune {
								check, _, e := df302Diff(s, inv, target, nil, false)
								if e != nil || !slices.Equal(out, check) {
									t.Fatal("ordered exact needs", i, e)
								}
							}
							hist.nodes += st.nodes
							hist.rows += st.rows
							hist.skipped += st.skipped
							hist.skippedRows += st.skippedRows
							hist.readBytes += st.readBytes
							hist.memoBytes += st.memoBytes
							total += len(out)
						}
						out, ct, e := df302Diff(s, inv, control, handles, prune)
						if e != nil {
							t.Fatal(e)
						}
						if prune {
							check, _, e := df302Diff(s, inv, control, nil, false)
							if e != nil || !slices.Equal(out, check) {
								t.Fatal("control exact", e)
							}
						}
						if handles != nil {
							handles.close()
						}
						t.Logf("family=%s memo=%t prune=%t rep=%d base_nodes=%d base_rows=%d base_wall=%s target_nodes=%d target_rows=%d skipped_nodes=%d skipped_rows=%d uncached_node_bytes=%d memo_node_bytes=%d needs=%d target_compare_wall=%s control_nodes=%d control_rows=%d control_skipped=%d control_needs=%d", c.name, memo, prune, rep, base.nodes, base.rows, baseWall, hist.nodes, hist.rows, hist.skipped, hist.skippedRows, hist.readBytes, hist.memoBytes, total, elapsed, ct.nodes, ct.rows, ct.skipped, len(out))
					}
				}
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("native deep verification", e, v.Issues)
			}
		})
	}
}
