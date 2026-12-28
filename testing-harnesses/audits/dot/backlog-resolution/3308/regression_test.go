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
	"strings"
	"testing"
)

type actualFileVal3308 struct {
	present bool
	raw     []byte
}

func TestBacklogActualAnnotatedFileTreeResolve3308(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type receipt struct {
		Mode, File                string
		WireSHA                   string `json:"wire_sha"`
		WireBytes                 int64  `json:"wire_bytes"`
		Rows                      int64
		RowGroups                 int `json:"row_groups"`
		InlineBytes, LocatorBytes int64
	}
	var producers struct{ Receipts []receipt }
	raw, e := os.ReadFile("/tmp/zs-resume/studies/3307/out/result.json")
	must(e)
	must(json.Unmarshal(raw, &producers))
	var refs struct {
		SourceSHA map[string]string `json:"source_sha"`
		Modes     []struct {
			Mode       string
			LogicalSHA string `json:"logical_sha"`
		}
		LogicalBytes int64 `json:"logical_bytes"`
		Rows         int
	}
	raw, e = os.ReadFile("/tmp/zs-resume/studies/3138/out/result.json")
	must(e)
	must(json.Unmarshal(raw, &refs))
	if len(producers.Receipts) != 3 || len(refs.SourceSHA) != 3 || refs.Rows != 474 {
		t.Fatal("actual receipt")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	base := "/workspace/scratch/59970b1bf780"
	sizes := map[string]int64{}
	put := func(p, pin, name string) {
		b, e := os.ReadFile(p)
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != pin {
			t.Fatal("actual source pin", name)
		}
		f, e := w.OpenFile("/"+name, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		n, e := f.WriteAt(b, 0)
		must(e)
		if n != len(b) {
			t.Fatal("short native import")
		}
		must(f.Close())
		sizes[name] = int64(len(b))
	}
	for name, pin := range refs.SourceSHA {
		put(filepath.Join(base, "zs-cog-history3110", name), pin, name)
	}
	for _, r := range producers.Receipts {
		put(filepath.Join(base, "zs-annotated-file3307", r.File), r.WireSHA, r.File)
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	defer rd.Close()
	// Explicit local immutable tree path allowlist, never interpret a URI as a network target.
	type bound struct {
		file io.ReaderAt
		size int64
	}
	src := map[string]bound{}
	for name, pin := range refs.SourceSHA {
		f, e := rd.Open("/" + name)
		must(e)
		h := sha256.New()
		_, e = io.Copy(h, io.NewSectionReader(f, 0, sizes[name]))
		must(e)
		if fmt.Sprintf("%x", h.Sum(nil)) != pin {
			t.Fatal("pinned native source differs")
		}
		src[name] = bound{f, sizes[name]}
	}
	contains := func(r map[string]actualFileVal3308, k string) bool { return r[k].present }
	resolve := func(row map[string]actualFileVal3308) ([]byte, int64, error) {
		if !contains(row, "checksum") {
			return nil, 0, fmt.Errorf("explicit digest required")
		}
		checksum := string(row["checksum"].raw)
		if !strings.HasPrefix(checksum, "SHA-256:") {
			return nil, 0, fmt.Errorf("explicit SHA-256 required")
		}
		var b []byte
		var locator int64
		if contains(row, "inline") {
			b = bytes.Clone(row["inline"].raw)
		}
		if contains(row, "uri") {
			name := string(row["uri"].raw)
			v, ok := src[name]
			if !ok || !contains(row, "offset") || !contains(row, "size") {
				return nil, 0, fmt.Errorf("not explicitly bound local source/range")
			}
			o := int64(binary.LittleEndian.Uint64(row["offset"].raw))
			n := int64(binary.LittleEndian.Uint64(row["size"].raw))
			if o < 0 || n < 0 || o > v.size || n > v.size-o {
				return nil, 0, fmt.Errorf("bounded source range")
			}
			q := make([]byte, n)
			if n != 0 {
				if _, e := io.ReadFull(io.NewSectionReader(v.file, o, n), q); e != nil {
					return nil, 0, e
				}
			}
			locator = n
			if contains(row, "inline") && !bytes.Equal(b, q) {
				return nil, 0, fmt.Errorf("inline and locator differ")
			}
			b = q
		} else if !contains(row, "inline") {
			return nil, 0, fmt.Errorf("no file content")
		}
		if fmt.Sprintf("SHA-256:%x", sha256.Sum256(b)) != checksum {
			return nil, 0, fmt.Errorf("bound content digest differs")
		}
		return b, locator, nil
	}
	for _, r := range producers.Receipts {
		f, e := rd.Open("/" + r.File)
		must(e)
		size := sizes[r.File]
		if size != r.WireBytes {
			t.Fatal("actual producer size")
		}
		read := func(o, n int64) ([]byte, error) {
			if o < 0 || n < 0 || o > size || n > size-o {
				return nil, fmt.Errorf("range")
			}
			b := make([]byte, n)
			_, e := io.ReadFull(io.NewSectionReader(f, o, n), b)
			return b, e
		}
		pm, e := pqReadMeta(size, read, 0)
		must(e)
		g, ok := pm.have["asset"]
		if !ok || g.leaves != 6 {
			t.Fatal("actual asset")
		}
		kind, ok := tcGet[*tcFields](pm.schema[g.from], 10)
		if !ok || len(*kind) != 1 || (*kind)[0].id != 19 {
			t.Fatal("not actual FILE annotation")
		}
		native, e := repPQOpen(f, size, repPQLimits{})
		must(e)
		if native.NumRows != r.Rows || len(native.RowGroups) != r.RowGroups || len(native.Columns) != 7 {
			t.Fatal("actual native geometry")
		}
		h := sha256.New()
		var count int
		var bytesTotal, locTotal, inlineTotal int64
		var groupRows []int64
		var wrong bool
		for gi, rg := range native.RowGroups {
			rows := make([]map[string]actualFileVal3308, int(rg.NumRows))
			for i := range rows {
				rows[i] = map[string]actualFileVal3308{}
			}
			for ci, col := range native.Columns {
				a := repPQNewAnalyzer(f, native, repPQLimits{})
				var values [][]byte
				var levels []int
				lv := func(b []byte, n int) error {
					u, k := binary.Uvarint(b)
					if k != len(b) || int(u>>4) != n || int(u&15) > col.MaxDef || n > len(rows)-len(levels) {
						return fmt.Errorf("level run")
					}
					for i := 0; i < n; i++ {
						levels = append(levels, int(u&15))
					}
					return nil
				}
				opaque, e := a.Content(&rg.Chunks[ci], func(b []byte) error { values = append(values, bytes.Clone(b)); return nil }, lv)
				must(e)
				if opaque {
					t.Fatal("actual native opaque", r.Mode, gi, col.Path)
				}
				must(a.FinishColumn(ci, lv))
				if col.MaxDef != 1 || col.MaxRep != 0 || len(levels) != len(rows) {
					t.Fatal("actual nested geometry", col.Path, col.MaxDef, col.MaxRep, len(levels))
				}
				key := col.Path[len(col.Path)-1]
				vi := 0
				for i, l := range levels {
					if l == 0 {
						continue
					}
					if vi >= len(values) {
						t.Fatal("missing decoded value")
					}
					b := values[vi]
					vi++
					switch col.Phys {
					case repPQTInt32:
						if len(b) != 4 {
							t.Fatal("int32")
						}
					case repPQTInt64:
						if len(b) != 8 {
							t.Fatal("int64")
						}
					case repPQTByteArr:
						if len(b) < 4 || int(binary.LittleEndian.Uint32(b)) != len(b)-4 {
							t.Fatal("byte array")
						}
						b = b[4:]
					default:
						t.Fatal("unexpected physical type", col.Phys)
					}
					rows[i][key] = actualFileVal3308{true, b}
				}
				if vi != len(values) {
					t.Fatal("remaining values")
				}
			}
			groupRows = append(groupRows, rg.NumRows)
			for _, row := range rows {
				if len(row["id"].raw) != 4 || binary.LittleEndian.Uint32(row["id"].raw) != uint32(count) {
					t.Fatal("exact ordered row", count)
				}
				b, loc, e := resolve(row)
				must(e)
				h.Write(binary.LittleEndian.AppendUint64(nil, uint64(len(b))))
				h.Write(b)
				bytesTotal += int64(len(b))
				locTotal += loc
				if contains(row, "inline") {
					inlineTotal += int64(len(row["inline"].raw))
				}
				count++
				if !wrong && contains(row, "uri") && contains(row, "offset") && string(row["uri"].raw) == "v0.tif" {
					old := row["uri"]
					row["uri"] = actualFileVal3308{true, []byte("v1.tif")}
					if _, _, e = resolve(row); e == nil {
						t.Fatal("stale named source unexpectedly proved")
					}
					row["uri"] = old
					wrong = true
				}
			}
		}
		if count != refs.Rows || bytesTotal != refs.LogicalBytes || fmt.Sprintf("%x", h.Sum(nil)) != refs.Modes[0].LogicalSHA {
			t.Fatal("actual logical sequence differs", r.Mode, count, bytesTotal)
		}
		if r.Mode != "inline" && !wrong {
			t.Fatal("no actual distinct source control")
		}
		t.Logf("actual annotated %s rows=%d groups=%v source logical=%d inline=%d locator=%d digest=%x", r.Mode, count, groupRows, bytesTotal, inlineTotal, locTotal, h.Sum(nil))
	}
	must(rd.Check())
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
