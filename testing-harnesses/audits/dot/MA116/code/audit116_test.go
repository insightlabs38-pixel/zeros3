package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"
)

type asset116 struct {
	name string
	buf  []byte
	f    *repCLFile
}

func assets116(t testing.TB) []asset116 {
	t.Helper()
	var files []string
	for _, pat := range strings.Split(os.Getenv("MA116_INPUTS"), ":") {
		if pat == "" {
			continue
		}
		list, e := filepath.Glob(pat)
		if e != nil || len(list) == 0 {
			t.Fatal(pat, e)
		}
		files = append(files, list...)
	}
	if len(files) == 0 {
		t.Skip("set MA116_INPUTS")
	}
	sort.Strings(files)
	out := make([]asset116, 0, len(files))
	for _, name := range files {
		a, e := os.ReadFile(name)
		if e != nil {
			t.Fatal(e)
		}
		f, e := repCLParse(bytes.NewReader(a), int64(len(a)), repCLLimits{})
		if e != nil {
			t.Fatal(name, e)
		}
		out = append(out, asset116{filepath.Base(name), a, f})
	}
	return out
}

func (a asset116) context(t testing.TB) *repCLCtx {
	t.Helper()
	src := &repCLclrSource{r: bytes.NewReader(a.buf), size: int64(len(a.buf)), lo: -1}
	c, e := repCLnewCtxAt(a.f, src, 3)
	if e != nil {
		t.Fatal(a.name, e)
	}
	c.Auto = 12
	c.Marks = repCLderiveMarksAt(c)
	if e = c.BuildOwners(); e != nil {
		t.Fatal(a.name, e)
	}
	if e = repCLcomputeIdentities(c); e != nil {
		t.Fatal(a.name, e)
	}
	var extra []int
	start := 0
	for i, h := range c.strEnds {
		end := int(h)
		if i%7 == 0 && end-start > 3 {
			pos := start + 2
			if c.str[pos]&0xc0 != 0x80 {
				extra = append(extra, pos)
			}
		}
		start = end + 1
	}
	if e = c.SetStrExtra(extra); e != nil {
		t.Fatal(a.name, e)
	}
	return c
}

func receipt116(t testing.TB, ix *repIXClassIndex) [32]byte {
	t.Helper()
	h := sha256.New()
	handles := ix.members
	if !ix.unique {
		handles = make([]int, len(ix.handles))
		for i, r := range ix.handles {
			handles[i] = r.h
		}
	}
	var b [24]byte
	for _, x := range handles {
		wire, e := ix.Put(b[:0], x)
		if e != nil {
			t.Fatal("put candidate", x, e)
		}
		y, rest, e := ix.Get(wire)
		if e != nil || y != x || len(rest) > 0 {
			t.Fatal("get candidate", x, y, e)
		}
		var k [10]byte
		h.Write(binary.AppendVarint(k[:0], int64(x)))
		h.Write(binary.AppendUvarint(k[:0], uint64(len(wire))))
		h.Write(wire)
	}
	for _, id := range ix.pi.ids {
		h.Write(id[:])
	}
	var out [32]byte
	h.Sum(out[:0])
	return out
}

func live116(ix *repIXClassIndex) int {
	return cap(ix.members)*8 + cap(ix.handleOrder)*4 + cap(ix.starts)*4 + cap(ix.handles)*16 +
		cap(ix.pi.ids)*32 + cap(ix.pi.order)*4 + cap(ix.pi.widths) + cap(ix.pi.bucket)*4
}
func probe116(t testing.TB, c *repCLCtx, kind string) []*repIXClassIndex {
	t.Helper()
	switch kind {
	case "str":
		return []*repIXClassIndex{c.StrIndex()}
	case "us":
		return []*repIXClassIndex{c.USIndex()}
	case "guid":
		return []*repIXClassIndex{c.GuidIndex()}
	case "blob-pre":
		return []*repIXClassIndex{c.BlobIndex(false)}
	case "blob-all":
		c.SigReady()
		return []*repIXClassIndex{c.BlobIndex(true)}
	case "row", "row-warm":
		var out []*repIXClassIndex
		for _, set := range []uint8{repCLTTypeDef, repCLTTypeRef, repCLTMethodDef, repCLTField, repCLSetEmbType, repCLSetTokAny, repCLSetTokMethod, repCLSetTokField, repCLSetTokType, repCLSetCoded0 + repCLCTypeDefOrRef} {
			ix, e := c.RowIndex(set)
			if e != nil {
				t.Fatal(kind, set, e)
			}
			out = append(out, ix)
		}
		ix, e := c.rowIndexEx(repCLSetCoded0+repCLCTypeDefOrRef, repCLTTypeSpec)
		if e != nil {
			t.Fatal(kind, e)
		}
		return append(out, ix)
	}
	t.Fatal("unknown", kind)
	return nil
}

func clear116(c *repCLCtx, kind string) {
	switch kind {
	case "str":
		c.strIdx = nil
	case "us":
		c.usIdx = nil
	case "guid":
		c.guidIdx = nil
	case "blob-pre":
		c.blobPre = nil
		c.sigReady = false
		clear(c.blobDone)
	case "blob-all":
		c.blobAll = nil
		clear(c.blobDone)
	case "row":
		clear(c.rowIdx)
		clear(c.rowByTables)
	}
	c.workUsed = 0
}

var result116 []*repIXClassIndex

func TestMA116Directory(t *testing.T) {
	a := assets116(t)
	for _, f := range a {
		c := f.context(t)
		for _, kind := range []string{"str", "us", "guid", "blob-pre", "blob-all", "row", "row-warm"} {
			clear116(c, kind)
			var lo, hi runtime.MemStats
			runtime.ReadMemStats(&lo)
			start := time.Now()
			out := probe116(t, c, kind)
			elapsed := time.Since(start)
			runtime.ReadMemStats(&hi)
			if c.err != nil {
				t.Fatal(f.name, kind, c.err)
			}
			var capBytes, entries, dup, col int
			live := map[*repIXClassIndex]bool{}
			h := sha256.New()
			for _, ix := range out {
				k := receipt116(t, ix)
				h.Write(k[:])
				entries += len(ix.members)
				dup += ix.Duplicates()
				col += ix.Collisions()
				if !live[ix] {
					capBytes += live116(ix)
					live[ix] = true
				}
			}
			t.Logf("ix116\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%x\t%d\t%d\t%d",
				f.name, kind, entries, dup, col, c.workUsed, len(c.rowIdx), h.Sum(nil), capBytes,
				hi.TotalAlloc-lo.TotalAlloc, hi.Mallocs-lo.Mallocs)
			t.Logf("time116 %s %s %d", f.name, kind, elapsed.Nanoseconds())
		}
	}
}

func BenchmarkMA116Directory(b *testing.B) {
	for _, f := range assets116(b) {
		for _, kind := range []string{"str", "us", "guid", "blob-pre", "blob-all", "row", "row-warm"} {
			f, kind := f, kind
			b.Run(fmt.Sprintf("%s/%s", f.name, kind), func(b *testing.B) {
				c := f.context(b)
				if kind == "row-warm" {
					result116 = probe116(b, c, kind)
				}
				b.ReportAllocs()
				for b.Loop() {
					clear116(c, kind)
					result116 = probe116(b, c, kind)
				}
				if c.err != nil {
					b.Fatal(c.err)
				}
			})
		}
	}
}
