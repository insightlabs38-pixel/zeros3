package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type bergMap1935 map[string][]byte

func (m bergMap1935) read(name string) ([]byte, error) {
	b, ok := m[name]
	if !ok {
		return nil, fmt.Errorf("%w: %s", errBergMissing, name)
	}
	return b, nil
}
func (m bergMap1935) stat(name string, digest bool) (IcebergFile, error) {
	b, e := m.read(name)
	f := IcebergFile{Path: name, Size: int64(len(b))}
	if digest && e == nil {
		sum := sha256.Sum256(b)
		f.SHA256 = hex.EncodeToString(sum[:])
	}
	return f, e
}
func TestBacklogReferenceMultiBaseIceberg1935(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	ok(s.CreateBucket("data"))
	files, e := filepath.Glob("/tmp/zs-resume/studies/1933/data/*.parquet")
	ok(e)
	if len(files) != 6 {
		t.Fatal("source count")
	}
	id := newUUIDv7()
	type capture struct {
		m     bergMap1935
		state *bergState
		name  string
	}
	var captures []capture
	take := func(gen uint64) {
		v, e := s.tableOpen(id, gen)
		ok(e)
		defer v.close()
		m := bergMap1935{}
		ok(v.rd.Walk("", func(x FileTreeInfo) error {
			if x.Type == fs.ModeDir {
				return nil
			}
			if x.Type != 0 {
				return fmt.Errorf("not regular %s", x.Path)
			}
			f, e := v.rd.Open(x.Path)
			if e != nil {
				return e
			}
			b := make([]byte, f.Info.Size)
			n, e := f.ReadAt(b, 0)
			if n != len(b) {
				if e == nil {
					e = io.ErrUnexpectedEOF
				}
				return e
			}
			m[v.meta.Location+"/"+x.Path] = b
			return nil
		}))
		name := v.meta.Location + "/" + tableMetaPath(v.version)
		st, e := bergWalk(m, name, true)
		ok(e)
		// Stock export always carries current metadata and hint.
		hint := v.meta.Location + "/" + bergHint
		if b, yes := m[hint]; yes {
			sum := sha256.Sum256(b)
			st.files[hint] = &IcebergFile{Path: hint, Role: roleHint, Size: int64(len(b)), SHA256: hex.EncodeToString(sum[:])}
		}
		captures = append(captures, capture{m, st, name})
		t.Logf("native gen=%d files=%d snapshots=%d state=%s", gen, len(st.files), len(st.md.Snapshots), st.digest())
	}
	for i, p := range files {
		b, e := os.ReadFile(p)
		ok(e)
		k := filepath.Base(p)
		_, e = s.PutObject("data", k, b, "application/octet-stream", nil)
		ok(e)
		q := TableChange{Table: id, Create: i == 0, MergeSchema: true, Add: []TableAdd{{From: ComposeSource{Bucket: "data", Key: k}}}}
		res, e := s.TableChange(t.Context(), q)
		ok(e)
		if res.Status != "committed" {
			t.Fatal("native table commit", res.Status)
		}
		take(res.Generation)
	}
	// Remove one actual retained file, then expire historical snapshots to
	// exercise nonmonotonic closures rather than only append-only target sets.
	scan, e := s.TableScan(id, TableScanOptions{})
	ok(e)
	if len(scan.Files) != 6 {
		t.Fatal("native scan file count")
	}
	r, e := s.TableChange(t.Context(), TableChange{Table: id, Remove: []string{scan.Files[0].Path}})
	ok(e)
	take(r.Generation)
	r, e = s.TableChange(t.Context(), TableChange{Table: id, Expire: &TableExpire{Keep: 1}})
	ok(e)
	take(r.Generation)
	for _, targetIdx := range []int{5, 7} {
		target := captures[targetIdx]
		allNames := target.state.names()
		for _, baseIDs := range [][]int{{0, 1, 2}, {2, 3, 4}, {0, 2, 4}} {
			var universal, full, separate int64
			var payload []string
			missing := make([]map[string]bool, len(baseIDs))
			singleBytes := make([]int64, len(baseIDs))
			for i := range missing {
				missing[i] = map[string]bool{}
			}
			for _, name := range allNames {
				f := target.state.files[name]
				full += f.Size
				allHave := true
				for i, j := range baseIDs {
					b := captures[j].state.files[name]
					need := b == nil || b.Size != f.Size || b.SHA256 != f.SHA256 || f.Role == roleHint || name == target.name
					if need {
						allHave = false
						missing[i][name] = true
						singleBytes[i] += f.Size
					}
				}
				if !allHave {
					payload = append(payload, name)
					universal += f.Size
				}
			}
			for _, n := range singleBytes {
				separate += n
			}
			for i, j := range baseIDs {
				base := captures[j]
				reconstructed := bergMap1935{}
				// A base-independent payload contains what is missing from any supported
				// state. Every omitted item must independently match actual base bytes.
				for _, name := range allNames {
					f := target.state.files[name]
					var b []byte
					if slices.Contains(payload, name) {
						b = target.m[name]
					} else {
						b = base.m[name]
					}
					got := sha256.Sum256(b)
					if int64(len(b)) != f.Size || hex.EncodeToString(got[:]) != f.SHA256 {
						t.Fatal("payload/base identity", name)
					}
					reconstructed[name] = bytes.Clone(b)
				}
				v, e := bergWalk(reconstructed, target.name, true)
				ok(e)
				if v.digest() != target.state.digest() {
					t.Fatal("universal closure state")
				}
				// Selective member exactly matches one-base transport and never trusts
				// a base solely because its state string says so.
				for _, name := range allNames {
					if missing[i][name] {
						continue
					}
					b := base.m[name]
					if !bytes.Equal(b, target.m[name]) {
						t.Fatal("receiver omitted mismatch")
					}
				}
			}
			t.Logf("target=%d bases=%v full=%d separate=%d universal_once=%d universal_each=%d selective_sum=%d files=%d/%d single=%v", targetIdx, baseIDs, full, separate, universal, universal*int64(len(baseIDs)), separate, len(payload), len(allNames), singleBytes)
		}
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
