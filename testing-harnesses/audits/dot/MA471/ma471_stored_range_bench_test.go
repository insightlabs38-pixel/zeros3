package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestMA471NoVerifyLeavesDerivedEmpty(t *testing.T) {
	src := newRepMem()
	env := src.env(repProdLimits)
	env.Cache = newRepReadCache(8 << 20)
	env.noVerify = true // established test-only mode; no cross-call memoization assumed
	id, data := ma471Object(t, src, "parquetz3/wide-128-i32.parquet")
	if err := ma471Check(t, env, id, data); err != nil {
		t.Fatal(err)
	}
	if p := env.Cache.getDerived(id); p != nil {
		t.Fatal("test-only unverified reads must not install derived recipes")
	}
}

func BenchmarkMA471StoredRange(b *testing.B) {
	for _, cols := range []int{16, 128, 1024} {
		b.Run(fmt.Sprintf("columns=%d", cols), func(b *testing.B) {
			l := newAuthLab(b)
			name := fmt.Sprintf("wide-%d-i32.parquet", cols)
			data, e := os.ReadFile(filepath.Join("testing-harnesses/z3/parquetz3/testdata", name))
			if e != nil {
				b.Fatal(e)
			}
			l.put(name, data)
			root, _, e := l.s.repConstructAt(l.man(name), nil, nil, 0, true)
			if e != nil {
				b.Fatal(e)
			}
			off := int64(len(data)) / 2
			const length = 4096
			read := func() {
				p, e := seekRead(nil, l.s, root, off, length)
				if e != nil || !bytes.Equal(p, data[off:off+length]) {
					b.Fatalf("physical read differs: %v", e)
				}
			}
			read()
			_, cached := l.s.repCache().getDerived(root.Rep).(*repPQRecipe)
			if cached != (cols != 16 && os.Getenv("MA471_CANDIDATE") == "1") {
				b.Fatal("wrong warmed path")
			}
			for b.Loop() {
				read()
			}
		})
	}
}
