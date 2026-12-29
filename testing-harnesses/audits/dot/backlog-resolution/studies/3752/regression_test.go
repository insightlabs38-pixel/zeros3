package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math/bits"
	"math/rand"
	"os"
	"reflect"
	"sort"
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

type mbCount3752 struct {
	r            io.ReaderAt
	bytes, calls int64
}

func (r *mbCount3752) ReadAt(p []byte, at int64) (int, error) {
	n, e := r.r.ReadAt(p, at)
	r.bytes += int64(n)
	r.calls++
	return n, e
}
func TestBacklogNativeMumbling3752(t *testing.T) {
	base := "/workspace/scratch/59970b1bf780/zs-mumbling3751"
	m, e := os.ReadFile("/tmp/zs-resume/studies/3751/out/producer.json")
	if e != nil {
		t.Fatal(e)
	}
	type row struct {
		Name               string
		Limit, Cardinality int
		Ref                string `json:"reference_sha"`
		Positions          string `json:"position_sha"`
	}
	var rows []row
	if e = json.Unmarshal(m, &rows); e != nil {
		t.Fatal(e)
	}
	if len(rows) != 33 {
		t.Fatal("actual cases")
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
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
	_, e = w.SyncDir(base, "/", FileTreeSyncOptions{Checksum: true, NoXattrs: true})
	must(e)
	root, e := w.Commit()
	must(e)
	must(w.Close())
	verify := func(full bool) {
		r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
		must(e)
		defer r.Close()
		views := map[string]*mumblingView3752{}
		for _, row := range rows {
			f, e := r.Open("/" + row.Name + "/official.bin")
			must(e)
			p, e := r.Open("/" + row.Name + "/positions.bin")
			must(e)
			physical, e := io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
			must(e)
			if fmt.Sprintf("%x", sha256.Sum256(physical)) != row.Ref {
				t.Fatal("official wire identity", row.Name)
			}
			raw, e := io.ReadAll(io.NewSectionReader(p, 0, p.Info.Size))
			must(e)
			if fmt.Sprintf("%x", sha256.Sum256(raw)) != row.Positions || len(raw) != 4*row.Cardinality {
				t.Fatal("position identity", row.Name)
			}
			want := make([]int, row.Cardinality)
			set := map[int]bool{}
			for i := range want {
				want[i] = int(binary.LittleEndian.Uint32(raw[i*4:]))
				set[want[i]] = true
			}
			rr := &mbCount3752{r: f}
			x, e := openMumbling3752(rr, f.Info.Size)
			must(e)
			header := rr.bytes
			if x.card != row.Cardinality {
				t.Fatal("cardinality", row.Name)
			}
			must(x.validate(context.Background()))
			if rr.bytes != f.Info.Size {
				t.Fatal("full structural read", rr.bytes, f.Info.Size)
			}
			if full {
				got := make([]int, 0, len(want))
				must(x.visit(context.Background(), 0, row.Limit, func(i int) error { got = append(got, i); return nil }))
				if !reflect.DeepEqual(got, want) {
					t.Fatal("full exact positions", row.Name)
				}
			}
			rr.bytes = 0
			rr.calls = 0
			random := rand.New(rand.NewSource(3752))
			for i := 0; i < 128; i++ {
				pos := random.Intn(row.Limit)
				ok, e := x.contains(pos)
				must(e)
				if ok != set[pos] {
					t.Fatal("selected", row.Name, pos)
				}
			}
			if rr.bytes > 4096 {
				t.Fatal("bounded selected payload")
			}
			t.Logf("actual %s wire=%d cardinality=%d descriptor input=%d selected bytes=%d calls=%d reopen=%t", row.Name, f.Info.Size, x.card, header, rr.bytes, rr.calls, !full)
			views[row.Name] = x
		}
		// Cross three exact actual position sets: deleted and replaced disjoint,
		// union equals both. This is a proxy for v4 tracking, not a manifest reader.
		d, rep, u := views["actual-lines-deleted"], views["actual-lines-replaced"], views["actual-lines-union"]
		deletes := map[int]bool{}
		must(d.visit(context.Background(), 0, 300371, func(i int) error { deletes[i] = true; return nil }))
		must(rep.visit(context.Background(), 0, 300371, func(i int) error {
			if deletes[i] {
				return fmt.Errorf("overlap")
			}
			deletes[i] = true
			return nil
		}))
		count := 0
		must(u.visit(context.Background(), 0, 300371, func(i int) error {
			if !deletes[i] {
				return fmt.Errorf("missing union entry")
			}
			count++
			return nil
		}))
		if count != len(deletes) {
			t.Fatal("tracking union", count, len(deletes))
		}
	}
	verify(true)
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
	verify(false)
}
