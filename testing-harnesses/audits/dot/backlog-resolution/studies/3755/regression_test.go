package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math/bits"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
)

const mumblingMax3752 = 2097152

type mumblingView3752 struct {
	r        io.ReaderAt
	size     int64
	descs    []byte
	offsets  []int64
	card     int
	verified bool
}

func mbRead3752(r io.ReaderAt, size, at int64, p []byte) error {
	if at < 0 || int64(len(p)) > size-at {
		return io.ErrUnexpectedEOF
	}
	if len(p) == 0 {
		return nil
	}
	n, e := r.ReadAt(p, at)
	if n != len(p) {
		return io.ErrUnexpectedEOF
	}
	if e != nil && e != io.EOF {
		return e
	}
	return nil
}
func mbUnpack3752(p []byte, n, b int) ([]byte, error) {
	if b < 0 || b > 8 || len(p) != (n*b+7)/8 {
		return nil, fmt.Errorf("mumbling width")
	}
	a := make([]byte, n)
	if b == 0 {
		return a, nil
	}
	v, used, j := uint32(0), 0, 0
	for _, x := range p {
		v = v<<8 | uint32(x)
		used += 8
		for used >= b && j < n {
			used -= b
			a[j] = byte(v >> used & ((1 << b) - 1))
			j++
			v &= (1 << used) - 1
		}
	}
	if j != n || v != 0 {
		return nil, fmt.Errorf("mumbling padding")
	}
	return a, nil
}
func openMumbling3752(r io.ReaderAt, size int64) (*mumblingView3752, error) {
	if size < 6 || size > 300000 {
		return nil, fmt.Errorf("mumbling wire size")
	}
	var h [6]byte
	if e := mbRead3752(r, size, 0, h[:]); e != nil {
		return nil, e
	}
	if h[0] != 1 {
		return nil, fmt.Errorf("mumbling version")
	}
	card := int(h[1]) | int(h[2])<<8 | int(h[3])<<16
	n := int(h[4]) | int(h[5])<<8
	if n > 8192 || card > n*256 {
		return nil, fmt.Errorf("mumbling cardinality")
	}
	x := &mumblingView3752{r: r, size: size, card: card, descs: make([]byte, 0, n), offsets: make([]int64, n+1)}
	at := int64(6)
	for len(x.descs) < n {
		m := min(256, n-len(x.descs))
		var q [3]byte
		if e := mbRead3752(r, size, at, q[:]); e != nil {
			return nil, e
		}
		at += 3
		b, b2, exc, base := int(q[0]&15), int(q[0]>>4), int(q[1]), int(q[2])
		if b > 8 || b2 > 8-b || exc > m || (b2 == 0 && exc != 0) || (b2 != 0 && exc == 0) {
			return nil, fmt.Errorf("mumbling PFOR width")
		}
		primary := make([]byte, (m*b+7)/8)
		if e := mbRead3752(r, size, at, primary); e != nil {
			return nil, e
		}
		at += int64(len(primary))
		vals, e := mbUnpack3752(primary, m, b)
		if e != nil {
			return nil, e
		}
		indices := make([]byte, exc)
		if e = mbRead3752(r, size, at, indices); e != nil {
			return nil, e
		}
		at += int64(exc)
		packed := make([]byte, (exc*b2+7)/8)
		if e = mbRead3752(r, size, at, packed); e != nil {
			return nil, e
		}
		at += int64(len(packed))
		high, e := mbUnpack3752(packed, exc, b2)
		if e != nil {
			return nil, e
		}
		var seen [256]bool
		for j, i := range indices {
			if int(i) >= m || seen[i] || high[j] == 0 {
				return nil, fmt.Errorf("mumbling PFOR exception")
			}
			seen[i] = true
			vals[i] |= high[j] << b
		}
		for _, v := range vals {
			a := int(v) + base
			if a > 255 || a >= 64 {
				return nil, fmt.Errorf("mumbling descriptor")
			}
			x.descs = append(x.descs, byte(a))
		}
	}
	for i, d := range x.descs {
		x.offsets[i] = at
		size := int64(d)
		if d&32 != 0 {
			size = 32
		}
		at += size
	}
	x.offsets[n] = at
	if at != size {
		return nil, fmt.Errorf("mumbling payload size")
	}
	return x, nil
}
func (x *mumblingView3752) container(i int, p *[32]byte) (int, bool, error) {
	if i < 0 || i >= len(x.descs) {
		return 0, false, nil
	}
	d := x.descs[i]
	dense := d&32 != 0
	n := int(d)
	if dense {
		n = 32
	}
	if e := mbRead3752(x.r, x.size, x.offsets[i], p[:n]); e != nil {
		return 0, false, e
	}
	if dense {
		count := 0
		for _, b := range p[:n] {
			count += bits.OnesCount8(b)
		}
		if count < 32 {
			return 0, false, fmt.Errorf("mumbling dense cardinality")
		}
	} else {
		for j := 1; j < n; j++ {
			if p[j-1] >= p[j] {
				return 0, false, fmt.Errorf("mumbling sparse order")
			}
		}
	}
	return n, dense, nil
}
func (x *mumblingView3752) validate(ctx context.Context) error {
	var b [32]byte
	total := 0
	for i := range x.descs {
		if e := ctx.Err(); e != nil {
			return e
		}
		n, d, e := x.container(i, &b)
		if e != nil {
			return e
		}
		if d {
			for _, v := range b {
				total += bits.OnesCount8(v)
			}
		} else {
			total += n
		}
	}
	if total != x.card {
		return fmt.Errorf("mumbling cardinality")
	}
	x.verified = true
	return nil
}
func (x *mumblingView3752) contains(pos int) (bool, error) {
	if pos < 0 || pos >= mumblingMax3752 {
		return false, nil
	}
	var p [32]byte
	n, d, e := x.container(pos/256, &p)
	if e != nil {
		return false, e
	}
	j := pos % 256
	if d {
		return p[j/8]&(128>>(j%8)) != 0, nil
	}
	i := sort.Search(n, func(i int) bool { return int(p[i]) >= j })
	return i < n && int(p[i]) == j, nil
}
func (x *mumblingView3752) visit(ctx context.Context, lo, hi int, emit func(int) error) error {
	if lo < 0 || hi < lo || hi > mumblingMax3752 {
		return fmt.Errorf("mumbling interval")
	}
	var p [32]byte
	for i := lo / 256; i < len(x.descs) && i*256 < hi; i++ {
		if e := ctx.Err(); e != nil {
			return e
		}
		n, d, e := x.container(i, &p)
		if e != nil {
			return e
		}
		a, b := max(0, lo-i*256), min(256, hi-i*256)
		if d {
			for j := a; j < b; j++ {
				if p[j/8]&(128>>(j%8)) != 0 {
					if e := emit(i*256 + j); e != nil {
						return e
					}
				}
			}
		} else {
			for j := 0; j < n; j++ {
				v := int(p[j])
				if v >= a && v < b {
					if e := emit(i*256 + v); e != nil {
						return e
					}
				}
			}
		}
	}
	return nil
}
func TestBacklogNativeV4ManifestBitmap3755(t *testing.T) {
	base := "/workspace/scratch/59970b1bf780/zs-v4-subset3754"
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var m struct {
		Physical []struct {
			Location, SHA string
			Size          int64
		}
		Deleted, Replaced []int
		OldRows           int `json:"old_rows"`
		LiveRows          int `json:"live_rows"`
	}
	data, e := os.ReadFile("/tmp/zs-resume/studies/3754/out/producer.json")
	must(e)
	must(json.Unmarshal(data, &m))
	if len(m.Physical) != 107 || len(m.Deleted) != 8 || len(m.Replaced) != 32 {
		t.Fatal("actual producer geometry")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	_, e = w.SyncDir(base, "/", FileTreeSyncOptions{Checksum: true, NoXattrs: true})
	must(e)
	root, e := w.Commit()
	must(e)
	must(w.Close())
	r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	defer r.Close()
	for _, x := range m.Physical {
		f, e := r.Open("/" + x.Location)
		must(e)
		h := sha256.New()
		n, e := io.Copy(h, io.NewSectionReader(f, 0, f.Info.Size))
		must(e)
		if n != x.Size || fmt.Sprintf("%x", h.Sum(nil)) != x.SHA {
			t.Fatal("actual independent producer SHA", x.Location)
		}
	}
	for _, name := range []string{"root-1", "root-2"} {
		f, e := r.Open("/manifest/" + name + ".parquet")
		must(e)
		p, e := repPQOpen(f, f.Info.Size, repPQLimits{})
		must(e)
		rows := int(p.NumRows)
		if name == "root-1" && rows != 1 || name == "root-2" && rows != 33 {
			t.Fatal("physical root rows", name, rows)
		}
		info, e := pqDescribe(f.Info.Size, func(off, n int64) ([]byte, error) { b := make([]byte, n); _, e := f.ReadAt(b, off); return b, e })
		must(e)
		byID := map[int64]*dsField{}
		var walk func(*dsType)
		walk = func(t *dsType) {
			if t == nil {
				return
			}
			for i := range t.sub {
				x := &t.sub[i]
				byID[x.id] = x
				walk(x.typ)
			}
		}
		walk(info.root)
		for id, n := range map[int64]string{134: "content_type", 147: "tracking", 6: "deleted_positions", 7: "replaced_positions", 522: "dv"} {
			if byID[id] == nil || byID[id].name != n {
				t.Fatal("native field ID", id, n)
			}
		}
		readCol := func(path string) [][]byte {
			j := -1
			for i, c := range p.Columns {
				if strings.Join(c.Path, ".") == path {
					j = i
					break
				}
			}
			if j < 0 {
				t.Fatal("missing selected column", path)
			}
			a := repPQNewAnalyzer(f, p, repPQLimits{})
			out := make([][]byte, 0, rows)
			for _, g := range p.RowGroups {
				c := &g.Chunks[j]
				spec := a.spec(c.Col)
				if spec.MaxRep != 0 {
					t.Fatal("not scalar slot")
				}
				var dict *repPQdict
				must(p.Pages(f, c, func(pg *repPQPage, _ []byte) error {
					lv, v, _, e := a.readPage(c, pg, spec)
					if e != nil {
						return e
					}
					if pg.Type == repPQPageDict {
						vals, n, e := repPQdecodePlain(spec, v, int(pg.NumValues), a.Lim)
						if e != nil || n != len(v) {
							return fmt.Errorf("dictionary: %v", e)
						}
						dict = repPQnewDict(vals)
						return nil
					}
					if pg.Type != repPQPageData && pg.Type != repPQPageDataV2 {
						return fmt.Errorf("unexpected page")
					}
					pc, _, e := repPQdecodePage(pg, spec, dict, lv, v, a.Lim)
					if e != nil {
						return e
					}
					j := 0
					for k := 0; k < int(pg.NumValues); k++ {
						if spec.MaxDef > 0 && !spec.present(pc.defs[k]) {
							out = append(out, nil)
							continue
						}
						if j >= pc.vals.n {
							return fmt.Errorf("short decoded records")
						}
						b := bytes.Clone(pc.vals.at(j))
						j++
						if spec.Phys == repPQTByteArr {
							if len(b) < 4 || int(binary.LittleEndian.Uint32(b)) != len(b)-4 {
								return fmt.Errorf("byte array geometry")
							}
							b = b[4:]
						}
						out = append(out, b)
					}
					if j != pc.present {
						return fmt.Errorf("present count")
					}
					return nil
				}))
			}
			if len(out) != rows {
				t.Fatal("row alignment", path, len(out), rows)
			}
			return out
		}
		cols := map[string][]int{"tracking.deleted_positions": m.Deleted, "tracking.replaced_positions": m.Replaced, "manifest_info.dv": append(append([]int(nil), m.Deleted...), m.Replaced...)}
		for path, want := range cols {
			sort.Ints(want)
			v := readCol(path)
			for i, b := range v {
				if name == "root-1" || i > 0 {
					if b != nil {
						t.Fatal("unexpected optional vector", name, path, i)
					}
					continue
				}
				x, e := openMumbling3752(bytes.NewReader(b), int64(len(b)))
				must(e)
				must(x.validate(context.Background()))
				var got []int
				must(x.visit(context.Background(), 0, 72, func(i int) error { got = append(got, i); return nil }))
				if !reflect.DeepEqual(got, want) {
					t.Fatal("actual nested bitmap", path, got, want)
				}
				t.Logf("actual native v4-shaped column=%s rows=%d bitmap bytes=%d positions=%d", path, rows, len(b), len(got))
			}
		}
		c := readCol("content_type")
		status := readCol("tracking.status")
		for i, v := range c {
			if len(v) != 4 || len(status[i]) != 4 {
				t.Fatal("native typed field")
			}
			want := uint32(0)
			if i == 0 {
				want = 3
			}
			if binary.LittleEndian.Uint32(v) != want {
				t.Fatal("content type")
			}
			sv := uint32(4)
			if name == "root-1" {
				sv = 1
			}
			if binary.LittleEndian.Uint32(status[i]) != sv {
				t.Fatal("status")
			}
		}
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}
