package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// A test-only identity adapter onto the exact qualified 5451 directory.
// Require dense ordinary extents and full clipped coverage; use the native
// content+type fingerprint and retain absolute column offset and file size.
func key5458(fr *FileTreeFileReader, off, size, codec, n int64, typ *selType) (relHeaderKey, int, bool) {
	ext, e := fr.composeInput().rows(off, size)
	if e != nil {
		return relHeaderKey{}, 0, false
	}
	at := off
	for _, x := range ext {
		if x.start() != at || x.n <= 0 || x.end > off+size {
			return relHeaderKey{}, len(ext), false
		}
		if x.flags != ftChunk && x.flags != ftChunkOp && x.flags != ftInline {
			return relHeaderKey{}, len(ext), false
		}
		at = x.end
	}
	if at != off+size {
		return relHeaderKey{}, len(ext), false
	}
	in := &composeInput{rows: func(a, b int64) ([]ftExt, error) {
		if a != off || b != size {
			return nil, fmt.Errorf("not the same interval")
		}
		return ext, nil
	}}
	k, yes := factsKeyOf(in, off, size, codec, n, typ)
	return relHeaderKey{root: k, fileSize: fr.Info.Size, off: off, size: size, rows: n, codec: codec}, len(ext), yes
}

func TestNativeContentHeaderIdentity5458(t *testing.T) {
	raw, e := os.ReadFile(os.Getenv("ZS_PAGE5451_MANIFEST"))
	if e != nil {
		t.Fatal(e)
	}
	var files []file5451
	if e = json.Unmarshal(raw, &files); e != nil || len(files) != 4 {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	root, e := s.FileTreeCreate()
	if e != nil {
		t.Fatal(e)
	}
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = w.SyncDir(os.Getenv("ZS_PAGE5451_DIR"), "", FileTreeSyncOptions{Checksum: true, NoXattrs: true}); e != nil {
		t.Fatal(e)
	}
	root, e = w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	base := root
	rootOnly, content := &qpKnown{}, &qpKnown{}
	oracle := map[relHeaderKey][32]byte{}
	type metrics struct{ headers, hitsRoot, hitsContent, keys, extents, callsRoot, callsContent, bytesRoot, bytesContent, keyNs int64 }
	measure := func(name string, r *FileTreeRoot, paths []string, profiles []file5451, seed bool) metrics {
		t.Helper()
		rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
		if e != nil {
			t.Fatal(e)
		}
		defer rd.Close()
		var m metrics
		for ii, p := range profiles {
			fr, e := rd.Open(paths[ii])
			if e != nil {
				t.Fatal(e)
			}
			if fr.Info.Size != p.Size {
				t.Fatal("size")
			}
			mt, e := pqReadMeta(p.Size, func(off, n int64) ([]byte, error) { b := make([]byte, n); _, e := fr.ReadAt(b, off); return b, e }, 1<<24)
			if e != nil || mt.check() != nil {
				t.Fatal("metadata", e)
			}
			leaves := mt.selLeaves()
			var elements []*tcFields
			for _, x := range mt.schema[1:] {
				if kids, _ := tcGet[int64](x, 5); kids <= 0 {
					elements = append(elements, x)
				}
			}
			for _, q := range p.Tests {
				if q.Mode != "late" {
					continue
				}
				j := slices.IndexFunc(leaves, func(x selLeaf) bool { return x.name == q.Field })
				if j < 0 {
					t.Fatal("field")
				}
				g := mt.groups[q.Group]
				c := g.cols[j]
				l := relLeafOf(elements[j], &leaves[j])
				if l.why != "" {
					t.Fatal(l.why)
				}
				rk := relHeaderKey{root: r.commit, ino: fr.Info.Ino, fileSize: fr.Info.Size, off: c.off, size: c.size, rows: g.rows, codec: c.codec}
				start := time.Now()
				ck, n, ok := key5458(fr, c.off, c.size, c.codec, g.rows, &leaves[j].t)
				m.keyNs += time.Since(start).Nanoseconds()
				m.extents += int64(n)
				if !ok {
					ck = rk
				} else {
					m.keys++
					h := sha256.New()
					if n, e := io.Copy(h, io.NewSectionReader(fr, c.off, c.size)); e != nil || n != c.size {
						t.Fatal("oracle bytes", e)
					}
					digest := [32]byte(h.Sum(nil))
					if old, yes := oracle[ck]; yes && old != digest {
						t.Fatal("same recipe identity for different selected bytes")
					}
					oracle[ck] = digest
				}
				m.headers++
				for i, k := range []relHeaderKey{rk, ck} {
					read := &met5451{f: fr}
					col := &relColumn{r: read, name: p.File + ":" + q.Field, leaf: l, typ: l.typ, form: relForm(l.typ), codec: c.codec, from: c.off, end: c.off + c.size, rows: g.rows, last: -1, dictN: -1}
					cache := rootOnly
					if i == 1 {
						cache = content
					}
					col.setupHeaders(cache, k)
					if col.headerDir != nil {
						if i == 0 {
							m.hitsRoot++
						} else {
							m.hitsContent++
						}
					}
					if seed {
						for col.from < col.end {
							if e = col.header(); e != nil {
								t.Fatal(e)
							}
						}
						if col.known != g.rows {
							t.Fatal("seed rows")
						}
					} else {
						got, e := run5451(col, pick5451(q.Rows, q.Mode))
						if e != nil || got != q.SHA256 {
							t.Fatal(name, p.File, q.Field, got, q.SHA256, e)
						}
					}
					col.dropHeaderLearn()
					if i == 0 {
						m.callsRoot += read.calls
						m.bytesRoot += read.bytes
					} else {
						m.callsContent += read.calls
						m.bytesContent += read.bytes
					}
				}
			}
		}
		t.Logf("%s root%d %+v", name, r.Gen, m)
		return m
	}
	var paths []string
	for _, f := range files {
		paths = append(paths, f.File)
	}
	measure("original-seed", base, paths, files, true)
	warm := measure("original-warm", base, paths, files, false)
	if warm.hitsContent == 0 || warm.hitsRoot == 0 || warm.hitsContent != warm.hitsRoot {
		t.Fatal("warm admission", warm)
	}
	w, e = s.FileTreeOpen(base.Tree, base.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if e = w.Mkdir("unrelated-directory", 0755); e != nil {
		t.Fatal(e)
	}
	if e = w.Rename(paths[1], "renamed.parquet"); e != nil {
		t.Fatal(e)
	}
	moved, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	renamed := slices.Clone(paths)
	renamed[1] = "renamed.parquet"
	m := measure("metadata-rename", moved, renamed, files, false)
	if m.hitsRoot != 0 || m.hitsContent != warm.hitsContent {
		t.Fatal("generation content reuse", m, warm)
	}
	w, e = s.FileTreeOpen(moved.Tree, moved.Gen)
	if e != nil {
		t.Fatal(e)
	}
	h, e := w.OpenFile(renamed[0], os.O_WRONLY|os.O_TRUNC, 0644)
	if e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(os.Getenv("ZS_PAGE5451_DIR"), files[2].File))
	if e != nil {
		t.Fatal(e)
	}
	if n, e := h.WriteAt(b, 0); e != nil || n != len(b) {
		t.Fatal(n, e)
	}
	if e = h.Close(); e != nil {
		t.Fatal(e)
	}
	replaced, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	newProfiles := slices.Clone(files)
	newProfiles[0] = files[2]
	m = measure("content-replaced", replaced, renamed, newProfiles, false)
	if m.hitsRoot != 0 || m.hitsContent == 0 {
		t.Fatal("replacement", m)
	}
	old := measure("historical-original", base, paths, files, false)
	if old.hitsContent != warm.hitsContent || old.hitsRoot != warm.hitsRoot {
		t.Fatal("history", old, warm)
	}
	t.Logf("independent exact chunk digests%d", len(oracle))
}
