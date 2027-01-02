package main

import (
	"bufio"
	"bytes"
	"cmp"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"testing"
	"unsafe"
)

type pyEvent5410 struct {
	Project  string `json:"project"`
	Key      string `json:"key"`
	Filename string `json:"filename"`
	SHA      string `json:"sha256"`
	ID       string `json:"id"`
	T        int64  `json:"t"`
	V        int64  `json:"v"`
}
type src5410 struct {
	fs   []tqField
	rows [][]any
	at   int
	st   BagStats
}

func (x *src5410) fields() []tqField    { return x.fs }
func (x *src5410) ordered() []tqOrdered { return nil }
func (x *src5410) stats() *BagStats     { return &x.st }
func (x *src5410) close()               {}
func (x *src5410) next() (*bagBatch, error) {
	if x.at == len(x.rows) {
		return nil, nil
	}
	n := min(128, len(x.rows)-x.at)
	b := &bagBatch{n: n, cols: make([]tqCol, len(x.fs))}
	for j, f := range x.fs {
		b.cols[j].reset(f.class, n)
		for i := 0; i < n; i++ {
			b.cols[j].state[i] = TypedPresent
			switch v := x.rows[x.at+i][j].(type) {
			case string:
				b.cols[j].b[i] = []byte(v)
			case int64:
				b.cols[j].n[i] = typedOfInt(v)
			default:
				return nil, fmt.Errorf("unsupported test value")
			}
		}
	}
	x.at += n
	return b, nil
}
func collect5410(x bagOp) (out [][]any, e error) {
	fs := x.fields()
	for {
		b, e := x.next()
		if e != nil || b == nil {
			return out, e
		}
		for i := range b.rows() {
			r := make([]any, len(fs))
			at := b.at(i)
			for j, f := range fs {
				if f.class == tqClassInt {
					r[j] = b.cols[j].n[at].lo
					r[j] = int64(r[j].(uint64))
				} else {
					r[j] = string(b.cols[j].b[at])
				}
			}
			out = append(out, r)
		}
	}
}
func cmpRow5410(a, b []any, order []int) int {
	for _, j := range order {
		var c int
		switch v := a[j].(type) {
		case string:
			c = cmp.Compare(v, b[j].(string))
		case int64:
			c = cmp.Compare(v, b[j].(int64))
		}
		if c != 0 {
			return c
		}
	}
	return 0
}
func enableFastSpill5410(m *bagMem) bool {
	if m.size < 16384 || m.size > 65536 {
		return false
	}
	const slots = 4096
	cost := int64(m.size + 2*slots)
	if !m.take(cost) {
		return false
	}
	m.fastSpillBuf = make([]byte, m.size)
	m.fastSpillTab = make([]uint16, slots)
	return true
}
func TestNativeSortSpillCapacity5410(t *testing.T) {
	if unsafe.Sizeof(bagPage{}) != 48 {
		t.Fatal("bagPage metadata layout", unsafe.Sizeof(bagPage{}))
	}
	f, e := os.Open(os.Getenv("ZS_PYPI5410"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	g, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer g.Close()
	fs := []tqField{{Name: "project", Type: TypedType{Kind: TypedText}}, {Name: "key", Type: TypedType{Kind: TypedText}}, {Name: "filename", Type: TypedType{Kind: TypedText}}, {Name: "sha256", Type: TypedType{Kind: TypedText}}, {Name: "t", Type: TypedType{Kind: TypedInt64}}, {Name: "v", Type: TypedType{Kind: TypedInt64}}, {Name: "id", Type: TypedType{Kind: TypedText}}}
	for i := range fs {
		fs[i].seal()
	}
	var rows [][]any
	sc := bufio.NewScanner(g)
	sc.Buffer(make([]byte, 65536), 1<<20)
	for sc.Scan() {
		var v pyEvent5410
		if e = json.Unmarshal(sc.Bytes(), &v); e != nil {
			t.Fatal(e)
		}
		rows = append(rows, []any{v.Project, v.Key, v.Filename, v.SHA, v.T, v.V, v.ID})
	}
	if e = sc.Err(); e != nil || len(rows) != 21559 {
		t.Fatal(len(rows), e)
	}
	for _, key := range []int{0, 4, 6} {
		order := []int{key}
		for j := range fs {
			if j != key {
				order = append(order, j)
			}
		}
		want := slices.Clone(rows)
		slices.SortFunc(want, func(a, b []any) int { return cmpRow5410(a, b, order) })
		for _, budget := range []int64{1 << 20, 4 << 20, 8 << 20} {
			for _, cap := range []int64{0, 4 << 20, 5 << 20, 1 << 30} {
				for _, enabled := range []bool{false, true} {
					m, e := bagMemory(context.Background(), budget, t.TempDir(), cap)
					if e != nil {
						t.Fatal(e)
					}
					active := false
					if enabled {
						active = enableFastSpill5410(m)
					}
					x, e := bagSortBy(m, &src5410{fs: fs, rows: rows}, []bagOrder{{field: key}}, -1, 0)
					if e != nil {
						m.close()
						t.Fatal(e)
					}
					got, e := collect5410(x)
					x.close()
					if e == nil {
						if len(got) != len(want) {
							t.Fatal("rows", len(got), len(want))
						}
						for i := range got {
							if !slices.Equal(got[i], want[i]) {
								t.Fatal("sort mismatch", key, i)
							}
						}
					}
					if budget == 4<<20 && cap == 4<<20 {
						if active && e != nil {
							t.Fatal("capacity rescue", key, e, m.end, m.fastSpillPages, m.fastSpillSaved)
						}
						if !enabled && e == nil {
							t.Fatal("expected raw physical spill limit")
						}
					}
					if e == nil && m.end > cap {
						t.Fatal("physical cap", m.end, cap)
					}
					if !active && m.fastSpillPages != 0 {
						t.Fatal("unexpected compression")
					}
					t.Logf("key%d budget%d cap%d enabled%t active%t result%d error%v highWater%d written%d read%d compressedPages%d saved%d peak%d", key, budget, cap, enabled, active, len(got), e, m.end, m.written, m.read, m.fastSpillPages, m.fastSpillSaved, m.peak)
					m.close()
					if m.used != 0 {
						t.Fatal("charged bytes after close", m.used)
					}
				}
			}
		}
	}
	// Failure injection still owns the physical write. Compressed sort must not
	// suppress the injected failure; no scratch bytes survive close.
	m, e := bagMemory(context.Background(), 4<<20, t.TempDir(), 1<<30)
	if e != nil {
		t.Fatal(e)
	}
	if !enableFastSpill5410(m) {
		t.Fatal("scratch grant")
	}
	sentinel := errors.New("test write failure")
	m.failWrite = func() error { return sentinel }
	x, e := bagSortBy(m, &src5410{fs: fs, rows: rows}, []bagOrder{{field: 4}}, -1, 0)
	if e != nil {
		t.Fatal(e)
	}
	_, e = collect5410(x)
	x.close()
	if !errors.Is(e, sentinel) {
		t.Fatal("failure injection", e)
	}
	m.close()
	if m.used != 0 {
		t.Fatal("failed cleanup", m.used)
	}
}

func TestCompressedSpillControls5410(t *testing.T) {
	ctx := context.Background()
	m, e := bagMemory(ctx, 4<<20, t.TempDir(), 1<<20)
	if e != nil {
		t.Fatal(e)
	}
	if !enableFastSpill5410(m) {
		t.Fatal("scratch grant")
	}
	raw := bytes.Repeat([]byte("immutable test row"), 900)
	at, sum, stored, e := m.writeSpill5410(raw, true)
	if e != nil || stored >= len(raw) {
		t.Fatal("compression control", stored, e)
	}
	r := &bagRun{m: m, st: &BagStats{}, compress: true, pages: []bagPage{{at: at, n: int32(len(raw)), stored: int32(stored), sum: sum}}}
	out, e := r.read(0, make([]byte, len(raw)))
	if e != nil || !bytes.Equal(out, raw) {
		t.Fatal("exact compressed read", e)
	}
	bad := make([]byte, 1)
	if _, e = m.f.ReadAt(bad, at+int64(stored)-1); e != nil {
		t.Fatal(e)
	}
	bad[0] ^= 1
	if _, e = m.f.WriteAt(bad, at+int64(stored)-1); e != nil {
		t.Fatal(e)
	}
	if _, e = r.read(0, make([]byte, len(raw))); e == nil {
		t.Fatal("compressed checksum refusal")
	}
	m.close()
	if m.used != 0 {
		t.Fatal("cleanup", m.used)
	}
	cx, cancel := context.WithCancel(ctx)
	m, e = bagMemory(cx, 4<<20, t.TempDir(), 1<<20)
	if e != nil {
		t.Fatal(e)
	}
	if !enableFastSpill5410(m) {
		t.Fatal("scratch grant")
	}
	cancel()
	if _, _, _, e = m.writeSpill5410(raw, true); !errors.Is(e, context.Canceled) || m.f != nil {
		t.Fatal("cancel before write", e)
	}
	m.close()
	if m.used != 0 {
		t.Fatal("cancel cleanup", m.used)
	}
}
