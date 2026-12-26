package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestBacklogProtectedFullTableParserCost1684(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var ents []protMetaEnt
	var sourceBytes int64
	base := filepath.Join(runtime.GOROOT(), "src")
	ok(filepath.WalkDir(base, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		if len(ents) >= 16000 || sourceBytes > 160<<20 {
			return fs.SkipAll
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		if !info.Mode().IsRegular() || info.Size() > 512<<10 {
			return nil
		}
		b, e := os.ReadFile(path)
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(base, path)
		if e != nil {
			return e
		}
		x := protMetaEnt{path: "reference/" + filepath.ToSlash(rel), kind: protEntFile, size: int64(len(b)), mode: uint32(info.Mode().Perm()), mtime: info.ModTime().UnixNano()}
		for off := 0; off < len(b); off += protMetaPiece {
			end := min(len(b), off+protMetaPiece)
			x.rows = append(x.rows, protMetaRow{n: int64(end - off), pack: 1, sum: sha256.Sum256(b[off:end])})
		}
		ents = append(ents, x)
		sourceBytes += int64(len(b))
		return nil
	}))
	if len(ents) < 8000 {
		t.Fatal("real inventory too small")
	}
	src, e := os.ReadFile("/tmp/zs-base203/zeros3.go")
	ok(e)
	for _, name := range []string{"reference/continued-a", "reference/continued-z"} {
		x := protMetaEnt{path: name, kind: protEntFile, size: 4096 * 4097, mode: 0600}
		for i := 0; i < 4097; i++ {
			off := (i * 1093) % (len(src) - 4096)
			x.rows = append(x.rows, protMetaRow{n: 4096, pack: 1, sum: sha256.Sum256(src[off : off+4096])})
		}
		ents = append(ents, x)
	}
	slices.SortFunc(ents, func(a, b protMetaEnt) int { return strings.Compare(a.path, b.path) })
	var pieces [][]byte
	var tableBytes int64
	ok(encodeProtTable(ents, func(b []byte) error { pieces = append(pieces, bytes.Clone(b)); tableBytes += int64(len(b)); return nil }))
	t.Logf("parser1684 native files=%d pieces=%d table_bytes=%d source_file_bytes=%d", len(ents), len(pieces), tableBytes, sourceBytes)
	for trial, stock := range []bool{true, false, false, true, true, false} {
		runtime.GC()
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		start := time.Now()
		var got []protMetaEnt
		for j := 0; j < 4; j++ {
			got = nil
			for _, p := range pieces {
				var e error
				if stock {
					got, e = decodeProtTableStock1677(p, got)
				} else {
					got, e = decodeProtTable(p, got)
				}
				ok(e)
			}
		}
		wall := time.Since(start)
		runtime.ReadMemStats(&after)
		if !reflect.DeepEqual(got, ents) {
			t.Fatal(fmt.Sprint("exact full table ", stock))
		}
		t.Logf("parser1684 trial=%d stock=%v wall_ns=%d alloc=%d", trial, stock, wall.Nanoseconds(), after.TotalAlloc-before.TotalAlloc)
	}
}
