package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestMA471StoredWide(t *testing.T) {
	for _, n := range []int{16, 128, 1024} {
		t.Run(fmt.Sprintf("width-%d", n), func(t *testing.T) {
			name := fmt.Sprintf("wide-%d-i32.parquet", n)
			data, e := os.ReadFile(filepath.Join("testing-harnesses/z3/parquetz3/testdata", name))
			mustOK(t, e)
			a := newAuthLab(t)
			a.put(name, data)
			root, _, e := a.s.repConstructAt(a.man(name), nil, nil, 0, true)
			mustOK(t, e)
			src := a.s.newRepSource(root.Descs, nil)
			defer src.close()
			env := &repEnv{Src: src, Limits: repProdLimits, Cache: a.s.repCache()}
			c, e := env.open(root.Rep)
			mustOK(t, e)
			if c.Rep.Kind != repKindParquet {
				t.Fatalf("kind %d", c.Rep.Kind)
			}
			for _, off := range []int64{0, int64(len(data)) / 4, int64(len(data)) / 2, int64(len(data)) / 4} {
				length := min(int64(len(data))-off, 4096)
				p, e := seekRead(t, a.s, root, off, length)
				if e != nil || !bytes.Equal(p, data[off:off+length]) {
					t.Fatalf("native store range: %v", e)
				}
			}
			v, _ := env.Cache.getDerived(root.Rep).(*repPQRecipe)
			want := n != 16 && os.Getenv("MA471_CANDIDATE") == "1"
			if (v != nil) != want {
				t.Fatalf("native store derived entry %v, want %v", v != nil, want)
			}
			if v != nil && v.borrowedMembers != nil {
				t.Fatal("retaining borrowed members")
			}
		})
	}
}

func BenchmarkMA471DerivedMiss(b *testing.B) {
	for _, n := range []int{128, 1024} {
		name := fmt.Sprintf("wide-%d-i32.parquet", n)
		b.Run(name, func(b *testing.B) {
			src := newRepMem()
			id, p := ma471Object(b, src, "parquetz3/"+name)
			e := src.env(repProdLimits)
			original, err := e.open(id)
			if err != nil {
				b.Fatal(err)
			}
			off := int64(len(p)) / 2
			length := min(int64(len(p))-off, 4096)
			for b.Loop() {
				cold := *e
				cold.Cache = newRepReadCache(8 << 20)
				one := *original
				one.env = &cold
				if _, err := repSCParquetRangeTo(&one, io.Discard, off, length); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
