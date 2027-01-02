package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"unsafe"
)

type met5451 struct {
	calls, bytes int64
	f            io.ReaderAt
}

func (m *met5451) ReadAt(b []byte, off int64) (int, error) {
	n, e := m.f.ReadAt(b, off)
	m.calls++
	m.bytes += int64(n)
	return n, e
}

type file5451 struct {
	File, SHA256 string
	Size         int64
	Tests        []struct {
		Group               int
		Field, Mode, SHA256 string
		Rows                int
	}
}

func pick5451(n int, mode string) []int {
	var out []int
	switch mode {
	case "first":
		return []int{0}
	case "late":
		return []int{n - 1}
	case "cluster":
		for i := n / 2; i < min(n, n/2+64); i++ {
			out = append(out, i)
		}
	case "sparse":
		for i := 0; i < 64; i++ {
			out = append(out, i*(n-1)/63)
		}
		out = slices.Compact(out)
	case "full":
		for i := 0; i < n; i++ {
			out = append(out, i)
		}
	}
	return out
}
func run5451(c *relColumn, ids []int) (string, error) {
	h := sha256.New()
	for i := 0; i < len(ids); {
		base := ids[i] / 128 * 128
		j := i
		var sel []int32
		for j < len(ids) && ids[j] < base+128 {
			sel = append(sel, int32(ids[j]-base))
			j++
		}
		var out RelCol
		var states []TypedState
		if _, e := c.ahead(int64(base), sel, 1<<30); e != nil {
			return "", e
		}
		if e := c.fill(&out, &states, int64(base), sel, 128); e != nil {
			return "", e
		}
		for _, k := range sel {
			v := out.Value(c.typ, k)
			if v.State != TypedPresent {
				h.Write([]byte{0})
				continue
			}
			h.Write([]byte{1})
			if c.typ.Kind == TypedInt64 {
				h.Write(binary.LittleEndian.AppendUint64(nil, uint64(v.Int())))
			} else if c.typ.Kind == TypedText {
				h.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(v.B))))
				h.Write(v.B)
			} else {
				return "", fmt.Errorf("unsupported test type")
			}
		}
		i = j
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
func TestNativeCompactCachedPageDirectory5474(t *testing.T) {
	manifest, e := os.ReadFile(os.Getenv("ZS_PAGE5451_MANIFEST"))
	if e != nil {
		t.Fatal(e)
	}
	var fs []file5451
	if e = json.Unmarshal(manifest, &fs); e != nil || len(fs) != 4 {
		t.Fatal(e, len(fs))
	}
	for _, f := range fs {
		raw, e := os.ReadFile(filepath.Join(os.Getenv("ZS_PAGE5451_DIR"), f.File))
		if e != nil || int64(len(raw)) != f.Size || fmt.Sprintf("%x", sha256.Sum256(raw)) != f.SHA256 {
			t.Fatal("producer file", f.File, e)
		}
		fl, e := os.Open(filepath.Join(os.Getenv("ZS_PAGE5451_DIR"), f.File))
		if e != nil {
			t.Fatal(e)
		}
		m, e := pqReadMeta(f.Size, func(off, n int64) ([]byte, error) { b := make([]byte, n); _, e := fl.ReadAt(b, off); return b, e }, 1<<24)
		if e != nil {
			t.Fatal(e)
		}
		if e = m.check(); e != nil {
			t.Fatal(e)
		}
		rep, e := repPQOpen(fl, f.Size, repPQLimits{})
		if e != nil {
			t.Fatal(e)
		}
		leaves := m.selLeaves()
		var elements []*tcFields
		for _, x := range m.schema[1:] {
			if kids, _ := tcGet[int64](x, 5); kids <= 0 {
				elements = append(elements, x)
			}
		}
		type cached struct {
			pages                          []relPage
			learnBytes, learnCalls, charge int64
			first                          int64
		}
		cache := map[[2]int]cached{}
		known := &qpKnown{}
		var cachedArms int
		for _, q := range f.Tests {
			j := slices.IndexFunc(leaves, func(x selLeaf) bool { return x.name == q.Field })
			if j < 0 {
				t.Fatal("field", q.Field)
			}
			l := relLeafOf(elements[j], &leaves[j])
			if l.why != "" {
				t.Fatal(l.why)
			}
			g := m.groups[q.Group]
			col := g.cols[j]
			ch := rep.RowGroups[q.Group].Chunks[j]
			if g.rows != int64(q.Rows) || ch.Start != col.off || ch.End != col.off+col.size {
				t.Fatal("geometry", f.File, q.Field, col.off, col.size, ch.Start, ch.End)
			}
			open := func(r io.ReaderAt) *relColumn {
				return &relColumn{r: r, name: f.File + ":" + q.Field, leaf: l, typ: l.typ, form: relForm(l.typ), codec: col.codec, from: col.off, end: col.off + col.size, rows: g.rows, last: -1, dictN: -1}
			}
			k := [2]int{q.Group, j}
			var digest [32]byte
			if _, e = hex.Decode(digest[:], []byte(f.SHA256)); e != nil {
				t.Fatal(e)
			}
			hk := relHeaderKey{root: digest, ino: uint64(j + 1), fileSize: f.Size, off: col.off, size: col.size, rows: g.rows, codec: col.codec}
			directory, ok := cache[k]
			if !ok {
				read := &met5451{f: fl}
				learn := open(read)
				learn.setupHeaders(known, hk)
				for learn.from < learn.end {
					if e = learn.header(); e != nil {
						t.Fatal("native directory", f.File, q.Field, e)
					}
				}
				if learn.known != learn.rows || len(learn.pages) == 0 || learn.from != learn.end {
					t.Fatal("native full header geometry")
				}
				if ch.OffIdx[0] < 0 || ch.OffIdx[1] <= 0 {
					t.Fatal("producer no index")
				}
				ix := make([]byte, ch.OffIdx[1])
				if _, e = fl.ReadAt(ix, ch.OffIdx[0]); e != nil {
					t.Fatal(e)
				}
				rdr := &tcReader{b: ix, most: 1 << 20}
				fields := rdr.fields(0)
				if rdr.err != nil {
					t.Fatal(rdr.err)
				}
				locations, yes := fields.list(1)
				if !yes || len(locations) != len(learn.pages) {
					t.Fatal("offset index page count", len(locations), len(learn.pages))
				}
				for i, p := range learn.pages {
					x := locations[i]
					off, a := tcGet[int64](x, 1)
					sz, b := tcGet[int64](x, 2)
					row, c := tcGet[int64](x, 3)
					if !a || !b || !c || off != p.h.Off || sz != p.h.End()-p.h.Off || row != p.row {
						t.Fatal("producer page index geometry", f.File, q.Field, i, off, sz, row, p.h.Off, p.h.End()-p.h.Off, p.row)
					}
				}
				directory = cached{pages: slices.Clone(learn.pages), learnBytes: read.bytes + int64(len(ix)), learnCalls: read.calls + 1, charge: int64(len(learn.pages)) * (int64(unsafe.Sizeof(relPage{})) + int64(unsafe.Sizeof(repPQPage{}))), first: learn.pages[0].h.Off}
				cache[k] = directory
				t.Logf("directory file%s group%d field%s pages%d rowCount%d learnBytes%d learnCalls%d retainedHeaderCharge%d", f.File, q.Group, q.Field, len(directory.pages), q.Rows, directory.learnBytes, directory.learnCalls, directory.charge)
			}
			for _, mode := range []string{"stock", "cache"} {
				read := &met5451{f: fl}
				c := open(read)
				used := false
				if mode == "cache" {
					c.setupHeaders(known, hk)
					used = c.headerDir != nil
					if used {
						cachedArms++
					}
				}

				ids := pick5451(q.Rows, q.Mode)
				got, e := run5451(c, ids)
				c.dropHeaderLearn()
				if e != nil || got != q.SHA256 {
					t.Fatal("selected exact", f.File, q.Group, q.Field, q.Mode, mode, got, q.SHA256, e)
				}
				t.Logf("file%s group%d field%s selection%s mode%s cached%t selected%d calls%d logicalReadBytes%d dataPages%d skipped%d nativePayloadBytes%d digest%s", f.File, q.Group, q.Field, q.Mode, mode, used, len(ids), read.calls, read.bytes, c.st.Pages, c.st.PagesSkipped, c.st.BytesRead, got)
			}
			if known.pageBuilding != 0 || known.pageExpanding != 0 {
				t.Fatal("retained transient reservation", known.pageBuilding, known.pageExpanding)
			}

		}
		if cachedArms == 0 {
			t.Fatal("no cached reader", f.File)
		}
		t.Log("cached arms", f.File, cachedArms)
		if e = fl.Close(); e != nil {
			t.Fatal(e)
		}
	}
}
