//go:build linux

package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

func ma10Key(i int, long bool) string {
	dir := ""
	if long {
		dir = strings.Repeat("migration/objects/", 10)
	}
	return fmt.Sprintf("b\x00%s%06d/item", dir, i)
}

func ma10Gen(t testing.TB, n int, long bool) *nsGen {
	t.Helper()
	dir := t.TempDir()
	if e := os.Mkdir(filepath.Join(dir, "tmp"), 0700); e != nil {
		t.Fatal(e)
	}
	s := &Store{root: dir, format: storeFormat{StoreID: "018f6849-5b29-7000-8000-000000000001"}}
	s.ns.init()
	ov := newBulkOverlay[*objectEntry]()
	for i := range n {
		ov.set(ma10Key(2*i, long), &objectEntry{size: int64(i + 1), seq: uint64(i + 1), manifestUUID: "018f6849-5b29-7000-8000-000000000001", etag: fmt.Sprintf("%032x", i), contentType: "application/json"})
	}
	ov.seal()
	g, _, e := s.nsWriteGeneration(&nsSnapshot{objOv: ov, buckets: []nsBucketRec{{Name: "b", Count: n}}})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(g.release)
	return g
}

func ma10Overlay(n int, long bool, spacing int) [][]nsKV[*objectEntry] {
	o := newBulkOverlay[*objectEntry]()
	for i := range n {
		var v *objectEntry
		if i%9 != 0 {
			v = &objectEntry{size: int64(1000 + i), contentType: strconv.Itoa(spacing)}
		}
		o.set(ma10Key(spacing*i+1, long), v)
	}
	o.seal()
	return o.blocks
}

func TestMA10MergeAndSeek(t *testing.T) {
	for _, long := range []bool{false, true} {
		g := ma10Gen(t, 220, long)
		tb, _ := g.tables()
		hot, old := ma10Overlay(190, long, 2), ma10Overlay(130, long, 3)
		model := map[string]int64{}
		for i := range 220 {
			model[ma10Key(2*i, long)] = int64(i + 1)
		}
		for _, layer := range [][][]nsKV[*objectEntry]{old, hot} {
			for _, block := range layer {
				for _, e := range block {
					if e.v == nil {
						delete(model, e.k)
					} else {
						model[e.k] = e.v.size
					}
				}
			}
		}
		keys := make([]string, 0, len(model))
		for k := range model {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		view := newNSView(tb, "", nsObjDead, g.decodeObject, hot, old)
		for _, from := range []string{"", ma10Key(3, long), ma10Key(177, long), ma10Key(439, long), "z", ""} {
			view.seek(from)
			for i := sort.SearchStrings(keys, from); i < len(keys); i++ {
				if !view.next() || string(view.key) != keys[i] {
					t.Fatalf("row %d after %q: %s %v", i, from, view.key, view.err)
				}
				got, e := view.value()
				if e != nil || got.size != model[keys[i]] {
					t.Fatalf("value at %q: %v %v", keys[i], got, e)
				}
			}
			if view.next() || view.err != nil {
				t.Fatalf("unexpected end %v", view.err)
			}
		}
	}
}

func BenchmarkMA10View(b *testing.B) {
	for _, long := range []bool{false, true} {
		g := ma10Gen(b, 1024, long)
		tb, _ := g.tables()
		hot, old := ma10Overlay(1024, long, 2), ma10Overlay(700, long, 3)
		probes := make([]string, 100)
		for i := range probes {
			probes[i] = ma10Key(i*21, long)
		}
		b.Run(fmt.Sprintf("seek/long-%t", long), func(b *testing.B) {
			v := newNSView(tb, "", nsObjDead, g.decodeObject, hot, old)
			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				v.seek(probes[i%len(probes)])
				if !v.next() {
					b.Fatal(v.err)
				}
			}
		})
		b.Run(fmt.Sprintf("scan/long-%t", long), func(b *testing.B) {
			v := newNSView(tb, "", nsObjDead, g.decodeObject, hot, old)
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				v.seek("")
				n := 0
				for v.next() {
					n++
				}
				if n < 1000 || v.err != nil {
					b.Fatal(n, v.err)
				}
			}
		})
	}
}

func ma10Metadata(t testing.TB, long bool) ([32]byte, map[[32]byte][]byte) {
	t.Helper()
	pages := make(map[[32]byte][]byte)
	b := newMetadataTree([32]byte{1, 5}, func(h [32]byte, raw []byte) error { pages[h] = bytes.Clone(raw); return nil })
	for i := range 512 {
		e := &objectEntry{manifestUUID: "018f6849-5b29-7000-8000-000000000001", size: int64(i), seq: uint64(i + 1), etag: fmt.Sprintf("%032x", i), contentType: "application/json"}
		if err := b.add([]byte(ma10Key(i, long)), e); err != nil {
			t.Fatal(err)
		}
	}
	root, err := b.finish()
	if err != nil {
		t.Fatal(err)
	}
	return root.sum, pages
}

func TestMA10MetadataAndBinding(t *testing.T) {
	for _, long := range []bool{false, true} {
		root, pages := ma10Metadata(t, long)
		i := 0
		rows, n, e := walkMetadataTree(root, func(h [32]byte) ([]byte, error) { return pages[h], nil }, func(k []byte, e *objectEntry) error {
			if string(k) != ma10Key(i, long) || e.size != int64(i) || e.seq != uint64(i+1) {
				return fmt.Errorf("row %d differs", i)
			}
			i++
			return nil
		})
		if e != nil || i != 512 || rows != 512 || n != len(pages) {
			t.Fatalf("walk: %d %d %d %v", i, rows, n, e)
		}
		t.Logf("metadata long=%t root=%x pages=%d rows=%d", long, root, n, rows)
	}
	for _, n := range []int{1, 300, 9000} {
		g := ma10Gen(t, n, true)
		r, verify, e := openNSGen(g.f, newNSPageCache())
		if e != nil {
			t.Fatal(e)
		}
		if e := verify(); e != nil || r.meta.Obj.Rows != n {
			t.Fatalf("binding %d: %v %d", n, e, r.meta.Obj.Rows)
		}
	}
}

func BenchmarkMA10Metadata(b *testing.B) {
	for _, long := range []bool{false, true} {
		root, pages := ma10Metadata(b, long)
		b.Run(fmt.Sprintf("long-%t", long), func(b *testing.B) {
			read := func(h [32]byte) ([]byte, error) { return pages[h], nil }
			visit := func([]byte, *objectEntry) error { return nil }
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				n, _, e := walkMetadataTree(root, read, visit)
				if n != 512 || e != nil {
					b.Fatal(n, e)
				}
			}
		})
	}
}

func BenchmarkMA10Generation(b *testing.B) {
	for _, n := range []int{1, 300, 16000} {
		g := ma10Gen(b, n, true)
		_, verify, e := openNSGen(g.f, newNSPageCache())
		if e != nil {
			b.Fatal(e)
		}
		b.Run(fmt.Sprintf("rows-%d", n), func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				if e := verify(); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
