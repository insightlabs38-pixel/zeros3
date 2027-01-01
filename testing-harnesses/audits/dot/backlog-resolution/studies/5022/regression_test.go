package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestFileTreeFinishScratch5022(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := filepath.Join(runtime.GOROOT(), "src", "cmd", "compile", "internal", "ssa")
	files, e := os.ReadDir(root)
	must(e)
	var body [][]byte
	body = append(body, []byte{})
	for _, f := range files {
		if !f.IsDir() && filepath.Ext(f.Name()) == ".go" {
			b, e := os.ReadFile(filepath.Join(root, f.Name()))
			must(e)
			body = append(body, b)
			if len(body) == 97 {
				break
			}
		}
	}
	if len(body) != 97 {
		t.Fatal("source files")
	}
	name := func(i int) string { return fmt.Sprintf("f%04d", i) }
	hashes := make([]string, len(body))
	tree, e := s.fileTreeNew()
	must(e)
	defer tree.Close()
	total := 0
	var limitCharge int64
	for i, b := range body {
		f, e := tree.OpenFile(name(i), os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o644)
		must(e)
		if len(b) > 0 {
			n, e := f.WriteAt(b, 0)
			must(e)
			if n != len(b) {
				t.Fatal("write")
			}
		}
		must(f.Close())
		sum := sha256.Sum256(b)
		hashes[i] = hex.EncodeToString(sum[:])
		total += len(b)
		limitCharge += int64(min(1<<20, max(1, len(b))))
	}
	for rep := 0; rep < 6; rep++ {
		for k := 0; k < 2; k++ {
			stock := (rep+k)%2 == 0
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			start := time.Now()
			for i := range body {
				f, e := tree.OpenFile(name(i), os.O_RDWR, 0)
				must(e)
				if stock {
					must(f.finishStock5022(hashes[i], FileTreeAttr{}))
				} else {
					must(f.finish(hashes[i], FileTreeAttr{}))
				}
				must(f.Close())
			}
			elapsed := time.Since(start)
			runtime.ReadMemStats(&after)
			t.Logf("rep=%d stock=%v files=%d body_bytes=%d scratch_charge=%d alloc=%d ns=%d", rep, stock, len(body), total, limitCharge, after.TotalAlloc-before.TotalAlloc, elapsed.Nanoseconds())
		}
	}
	f, e := tree.OpenFile(name(1), os.O_RDWR, 0)
	must(e)
	if e = f.finish(fmt.Sprintf("%064x", 42), FileTreeAttr{}); !errors.Is(e, errComposeSum) {
		t.Fatal("wrong digest", e)
	}
	must(f.finish(hashes[1], FileTreeAttr{}))
	must(f.Close())
	r, e := tree.Commit()
	must(e)
	rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
	must(e)
	defer rd.Close()
	for i, b := range body {
		f, e := rd.Open(name(i))
		must(e)
		got, e := io.ReadAll(io.NewSectionReader(f, 0, int64(len(b))))
		must(e)
		if !bytes.Equal(got, b) {
			t.Fatal("exact", i)
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
