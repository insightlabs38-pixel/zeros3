package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type countRead5082 struct {
	r        io.ReaderAt
	n, calls int64
}

func (r *countRead5082) ReadAt(p []byte, off int64) (int, error) {
	n, e := r.r.ReadAt(p, off)
	r.n += int64(n)
	r.calls++
	return n, e
}

type page5082 struct{ Offset, Size, First, Rows int64 }
type column5082 struct {
	Path        []string
	IndexOffset int64  `json:"index_offset"`
	IndexSize   int64  `json:"index_size"`
	IndexSHA    string `json:"index_sha"`
	Dictionary  *int64
	Data        int64
	ChunkBytes  int64 `json:"chunk_bytes"`
	Pages       []page5082
}
type group5082 struct {
	Rows    int64
	Columns []column5082
}
type file5082 struct {
	Path, SHA256 string
	Bytes        int64
	Groups       []group5082
}
type pair5082 struct{ metadata, value [32]byte }

func TestVariantPageSelectionReference5082(t *testing.T) {
	pairs := map[string]map[string]map[int]pair5082{}
	f, e := os.Open(os.Getenv("ZS_VARIANTPAIRS5082"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	sc := bufio.NewScanner(z)
	sc.Buffer(make([]byte, 64<<10), 8<<20)
	for sc.Scan() {
		var x struct {
			Source          string
			Path            []any
			Metadata, Value []byte
		}
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		if !strings.Contains(x.Source, "variant_multipage") && !strings.Contains(x.Source, "variant_one_row_pages") || len(x.Path) != 4 {
			continue
		}
		col := x.Path[3].(string)
		row := int(x.Path[0].(float64))
		a := pairs[x.Source]
		if a == nil {
			a = map[string]map[int]pair5082{}
			pairs[x.Source] = a
		}
		b := a[col]
		if b == nil {
			b = map[int]pair5082{}
			a[col] = b
		}
		b[row] = pair5082{sha256.Sum256(x.Metadata), sha256.Sum256(x.Value)}
	}
	if e = sc.Err(); e != nil {
		t.Fatal(e)
	}
	oracle, e := os.Open(os.Getenv("ZS_PAGEORACLE5082"))
	if e != nil {
		t.Fatal(e)
	}
	defer oracle.Close()
	sc = bufio.NewScanner(oracle)
	sc.Buffer(make([]byte, 64<<10), 8<<20)
	for sc.Scan() {
		var x file5082
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		path := filepath.Join(os.Getenv("ZS_ROOT5082"), x.Path)
		of, e := os.Open(path)
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.New()
		n, e := io.Copy(h, of)
		if e != nil || n != x.Bytes || hex.EncodeToString(h.Sum(nil)) != x.SHA256 {
			t.Fatal("source identity", path, e)
		}
		foot := &countRead5082{r: of}
		m, e := repPQOpen(foot, x.Bytes, repStructuredParquetLimits())
		if e != nil || len(m.RowGroups) != len(x.Groups) {
			t.Fatal(e)
		}
		rel := strings.TrimPrefix(x.Path, "fixtures/impala5076/")
		base := 0
		for gi, g := range x.Groups {
			rg := m.RowGroups[gi]
			if rg.NumRows != g.Rows {
				t.Fatal("group rows")
			}
			for _, mode := range []string{"first", "sparse", "boundary", "dense"} {
				keep := make(map[int]bool)
				switch mode {
				case "first":
					keep[0] = true
				case "sparse":
					for i := 0; i < int(g.Rows); i += 17 {
						keep[i] = true
					}
				case "boundary":
					keep[0] = true
					keep[int(g.Rows-1)] = true
					for _, c := range g.Columns {
						for j, p := range c.Pages {
							if j%7 == 0 {
								keep[int(p.First)] = true
								if p.First > 0 {
									keep[int(p.First)-1] = true
								}
							}
						}
					}
				case "dense":
					for i := 0; i < int(g.Rows); i++ {
						keep[i] = true
					}
				}
				var fullBytes, selectedBytes, indexBytes int64
				selectedPages, totalPages := 0, 0
				by := map[string]map[int][]byte{}
				for _, c := range g.Columns {
					ci := slices.IndexFunc(m.Columns, func(q repPQColumn) bool { return slices.Equal(q.Path, c.Path) })
					if ci < 0 {
						t.Fatal(c.Path)
					}
					ch := rg.Chunks[ci]
					if ch.OffIdx != [2]int64{c.IndexOffset, c.IndexSize} || ch.DataOff != c.Data || ch.TotalComp != c.ChunkBytes {
						t.Fatal("index metadata", c)
					}
					full := &countRead5082{r: of}
					q, e := pqDecodeFlat(full, m, &ch)
					if e != nil || int64(q.rows) != g.Rows {
						t.Fatal(e)
					}
					fullBytes += full.n
					stock := map[int][]byte{}
					at := 0
					for i := 0; i < q.rows; i++ {
						v := q.value(i, &at)
						if keep[i] {
							stock[i] = bytes.Clone(v)
						}
					}
					rr := &countRead5082{r: of}
					ix := make([]byte, c.IndexSize)
					if _, e = rr.ReadAt(ix, c.IndexOffset); e != nil {
						t.Fatal(e)
					}
					sum := sha256.Sum256(ix)
					if hex.EncodeToString(sum[:]) != c.IndexSHA {
						t.Fatal("offset index identity")
					}
					indexBytes += c.IndexSize
					var dict []byte
					if c.Dictionary != nil {
						if ch.DictOff != *c.Dictionary || c.Data <= *c.Dictionary {
							t.Fatal("dictionary extent")
						}
						dict = make([]byte, c.Data-*c.Dictionary)
						if _, e = rr.ReadAt(dict, *c.Dictionary); e != nil {
							t.Fatal(e)
						}
					} else if ch.DictOff >= 0 {
						t.Fatal("unexpected dictionary")
					}
					out := map[int][]byte{}
					for _, p := range c.Pages {
						totalPages++
						want := false
						for i := p.First; i < p.First+p.Rows; i++ {
							if keep[int(i)] {
								want = true
								break
							}
						}
						if !want {
							continue
						}
						selectedPages++
						raw := make([]byte, p.Size)
						if _, e = rr.ReadAt(raw, p.Offset); e != nil {
							t.Fatal(e)
						}
						ph, e := repPQParsePageHeader(raw, m.lim)
						if e != nil || int64(ph.HdrLen)+int64(ph.Comp) != p.Size || int64(ph.NumValues) != p.Rows {
							t.Fatal("physical page/index geometry", nameOf5082(c), p, e)
						}
						virt := append(bytes.Clone(dict), raw...)
						small := ch
						small.Start = 0
						small.End = int64(len(virt))
						small.NumValues = p.Rows
						flat, e := pqDecodeFlat(bytes.NewReader(virt), m, &small)
						if e != nil || int64(flat.rows) != p.Rows {
							t.Fatal("selected page decode", c.Path, p, e)
						}
						at := 0
						for i := 0; i < flat.rows; i++ {
							v := flat.value(i, &at)
							row := int(p.First) + i
							if keep[row] {
								out[row] = bytes.Clone(v)
							}
						}
					}
					if len(out) != len(stock) {
						t.Fatal("selected count", c.Path)
					}
					for i, v := range stock {
						w, ok := out[i]
						if !ok || !bytes.Equal(v, w) || (v == nil) != (w == nil) {
							t.Fatal("selected page mismatch", c.Path, i)
						}
					}
					selectedBytes += rr.n
					by[strings.Join(c.Path, ".")] = out
				}
				for group := range pairs[rel] {
					a, b := by[group+".metadata"], by[group+".value"]
					if a == nil || b == nil {
						t.Fatal("pair columns", group)
					}
					for i := range keep {
						m, v := a[i], b[i]
						w, ok := pairs[rel][group][base+i]
						if !ok {
							if m != nil || v != nil {
								t.Fatal("SQL null")
							}
							continue
						}
						if len(m) < 4 || len(v) < 4 || int(binary.LittleEndian.Uint32(m)) != len(m)-4 || int(binary.LittleEndian.Uint32(v)) != len(v)-4 {
							t.Fatal("pair extent")
						}
						if sha256.Sum256(m[4:]) != w.metadata || sha256.Sum256(v[4:]) != w.value {
							t.Fatal("source row pair", group, base+i)
						}
					}
				}
				t.Logf("source=%s group=%d mode=%s selected_rows=%d group_rows=%d pages=%d/%d full_logical=%d selected_logical=%d index=%d shared_footer=%d exact=true", rel, gi, mode, len(keep), g.Rows, selectedPages, totalPages, fullBytes, selectedBytes, indexBytes, foot.n)
			}
			base += int(g.Rows)
		}
		of.Close()
	}
	if e = sc.Err(); e != nil {
		t.Fatal(e)
	}
}
func nameOf5082(c column5082) string { return strings.Join(c.Path, ".") }
