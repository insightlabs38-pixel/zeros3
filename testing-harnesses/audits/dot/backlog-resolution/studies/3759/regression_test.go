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
	"path/filepath"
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
func TestBacklogNativeSequentialManifest3759(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type ref struct {
		Deleted, Replaced []int
		Root2             struct {
			Location, SHA string
			Size          int64
		} `json:"root2"`
		Leaf struct {
			Location, SHA string
			Size          int64
		}
	}
	var sparse, dense ref
	for name, x := range map[string]*ref{"sparse": &sparse, "dense": &dense} {
		b, e := os.ReadFile("/tmp/zs-resume/studies/3757/out/" + name + ".json")
		must(e)
		must(json.Unmarshal(b, x))
	}
	var seq struct {
		RootSHA  string `json:"root_sha"`
		RootSize int64  `json:"root_size"`
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3758/out/result.json")
	must(e)
	must(json.Unmarshal(b, &seq))
	names := []struct {
		Path, Dest, SHA string
		Size            int64
	}{
		{"/tmp/zs-resume/studies/3757/fixture/sparse-root-2.parquet", "sparse.parquet", sparse.Root2.SHA, sparse.Root2.Size},
		{"/tmp/zs-resume/studies/3757/fixture/dense-root-2.parquet", "dense.parquet", dense.Root2.SHA, dense.Root2.Size},
		{"/tmp/zs-resume/studies/3757/fixture/base-leaf.parquet", "leaf.parquet", dense.Leaf.SHA, dense.Leaf.Size},
		{"/tmp/zs-resume/studies/3758/out/sequential-root.parquet", "sequential.parquet", seq.RootSHA, seq.RootSize}}
	dir := t.TempDir()
	for _, x := range names {
		b, e := os.ReadFile(x.Path)
		must(e)
		if int64(len(b)) != x.Size || fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA {
			t.Fatal("actual physical input", x.Dest)
		}
		must(os.WriteFile(filepath.Join(dir, x.Dest), b, 0600))
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	w, e := s.fileTreeNew()
	must(e)
	_, e = w.SyncDir(dir, "/", FileTreeSyncOptions{Checksum: true, NoXattrs: true})
	must(e)
	root, e := w.Commit()
	must(e)
	must(w.Close())
	must(os.RemoveAll(dir))
	diff := func(a, b []int) []int {
		seen := map[int]bool{}
		for _, x := range b {
			seen[x] = true
		}
		var out []int
		for _, x := range a {
			if !seen[x] {
				out = append(out, x)
			}
		}
		sort.Ints(out)
		return out
	}
	union := append(append([]int(nil), dense.Deleted...), dense.Replaced...)
	sort.Ints(union)
	expected := map[string][]int{"tracking.deleted_positions": diff(dense.Deleted, sparse.Deleted), "tracking.replaced_positions": diff(dense.Replaced, sparse.Replaced), "manifest_info.dv": union}
	verify := func() {
		r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
		must(e)
		defer r.Close()
		for _, x := range names {
			f, e := r.Open("/" + x.Dest)
			must(e)
			h := sha256.New()
			n, e := io.Copy(h, io.NewSectionReader(f, 0, f.Info.Size))
			must(e)
			if n != x.Size || fmt.Sprintf("%x", h.Sum(nil)) != x.SHA {
				t.Fatal("native original SHA", x.Dest)
			}
		}
		f, e := r.Open("/sequential.parquet")
		must(e)
		p, e := repPQOpen(f, f.Info.Size, repPQLimits{})
		must(e)
		if p.NumRows != 254 || len(p.RowGroups) != 2 {
			t.Fatal("actual multi-group physical geometry", p.NumRows, len(p.RowGroups))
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
				t.Fatal("selected field", path)
			}
			a := repPQNewAnalyzer(f, p, repPQLimits{})
			out := make([][]byte, 0, int(p.NumRows))
			for _, g := range p.RowGroups {
				c := &g.Chunks[j]
				spec := a.spec(c.Col)
				if spec.MaxRep != 0 {
					t.Fatal("not scalar")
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
							return fmt.Errorf("short values")
						}
						b := bytes.Clone(pc.vals.at(j))
						j++
						if spec.Phys == repPQTByteArr {
							if len(b) < 4 || int(binary.LittleEndian.Uint32(b)) != len(b)-4 {
								return fmt.Errorf("byte array")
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
			if len(out) != int(p.NumRows) {
				t.Fatal("actual row alignment", path, len(out))
			}
			return out
		}
		for path, want := range expected {
			v := readCol(path)
			for i, b := range v {
				if i > 0 {
					if b != nil {
						t.Fatal("unexpected inline bitmap", path, i)
					}
					continue
				}
				x, e := openMumbling3752(bytes.NewReader(b), int64(len(b)))
				must(e)
				must(x.validate(context.Background()))
				var got []int
				must(x.visit(context.Background(), 0, 1056, func(i int) error { got = append(got, i); return nil }))
				if !reflect.DeepEqual(got, want) {
					t.Fatal("actual inline vector", path, len(got), len(want))
				}
				t.Logf("actual native multi-group %s bytes=%d count=%d", path, len(b), len(got))
			}
		}
		mod := readCol("tracking.modified_snapshot_id")
		sn := readCol("tracking.sequence_number")
		fs := readCol("tracking.file_sequence_number")
		loc := readCol("location")
		seen := map[string]bool{}
		old, new := 0, 0
		for i := range mod {
			if len(mod[i]) != 8 || len(sn[i]) != 8 || len(fs[i]) != 8 {
				t.Fatal("actual lineage slot", i)
			}
			m, n, k := binary.LittleEndian.Uint64(mod[i]), binary.LittleEndian.Uint64(sn[i]), binary.LittleEndian.Uint64(fs[i])
			if k != 1 {
				t.Fatal("file sequence")
			}
			if i == 0 {
				if m != 1003 || n != 1 {
					t.Fatal("manifest lineage")
				}
				continue
			}
			if seen[string(loc[i])] {
				t.Fatal("duplicate direct content")
			}
			seen[string(loc[i])] = true
			if m == 1002 && n == 2 {
				old++
			} else if m == 1003 && n == 3 {
				new++
			} else {
				t.Fatal("actual previous/current lineage", m, n)
			}
		}
		if old != 8 || new != 245 {
			t.Fatal("actual first/second modification", old, new)
		}
		t.Logf("actual native lineage old=%d new=%d cumulative=%d latest=%d", old, new, len(union), len(expected["tracking.deleted_positions"])+len(expected["tracking.replaced_positions"]))
	}
	verify()
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	path := s.root
	must(s.Close())
	s = nil
	s, e = OpenStore(path)
	must(e)
	verify()
}
