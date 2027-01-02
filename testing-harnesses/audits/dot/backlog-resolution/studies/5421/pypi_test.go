package main

import (
	"bufio"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"testing"
	"time"
	"unsafe"
)

func TestScopedSpillPyPI5421(t *testing.T) {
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
		for _, budget := range []int64{1 << 20, 2 << 20, 4 << 20, 8 << 20} {
			for _, geometry := range []int{0} {
				for _, cap := range []int64{0, 7 << 19, 4 << 20, 9 << 19, 5 << 20, 1 << 30} {
					for _, enabled := range []bool{false, true} {
						m, e := bagMemory(context.Background(), budget, t.TempDir(), cap)
						if e != nil {
							t.Fatal(e)
						}
						if geometry != 0 && geometry != m.size {
							delta := int64(geometry - m.size)
							if delta > 0 && !m.take(delta) {
								t.Fatal("geometry scratch admission")
							}
							if delta < 0 {
								m.charge(delta)
							}
							m.size = geometry
							m.scratch = make([]byte, 0, geometry)
						}
						stockSize := m.size
						active := false
						if enabled {
							active = enableScoped5421(m)
						}
						if m.size != stockSize {
							t.Fatal("global page geometry changed")
						}
						x, e := bagSortBy(m, &src5410{fs: fs, rows: rows}, []bagOrder{{field: key}}, -1, 0)
						if e != nil {
							m.close()
							t.Fatal(e)
						}
						start := time.Now()
						got, e := collect5410(x)
						elapsed := time.Since(start)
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
						if e != nil && !errors.Is(e, errBagSpill) && !errors.Is(e, errBagMemory) {
							t.Fatal("unexpected result", e)
						}
						if cap == 1<<30 && e != nil {
							t.Fatal("unrestricted sort failed", key, budget, geometry, enabled, e)
						}
						if e == nil && m.end > cap {
							t.Fatal("physical cap", m.end, cap)
						}
						if !active && m.fastSpillPages != 0 {
							t.Fatal("unexpected compression")
						}
						t.Logf("key%d budget%d cap%d geometry%d scoped%d enabled%t active%t result%d error%v highWater%d written%d read%d compressedPages%d saved%d peak%d elapsedNs%d", key, budget, cap, m.size, capOfWriter5421(m), enabled, active, len(got), e, m.end, m.written, m.read, m.fastSpillPages, m.fastSpillSaved, m.peak, elapsed.Nanoseconds())
						m.close()
						if m.used != 0 {
							t.Fatal("charged bytes after close", m.used)
						}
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
	if !enableScoped5421(m) {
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
