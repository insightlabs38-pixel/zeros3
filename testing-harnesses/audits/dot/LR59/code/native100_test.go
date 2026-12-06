package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ma100Files(t testing.TB) []string {
	t.Helper()
	var files []string
	for _, p := range strings.Split(os.Getenv("MA100_MANAGED"), ":") {
		f, e := filepath.Glob(p)
		if e != nil {
			t.Fatal(e)
		}
		files = append(files, f...)
	}
	if len(files) == 0 {
		t.Skip("set MA100_MANAGED")
	}
	return files
}
func ma100Managed(file string, data []byte, dir string, k, a int) ([]byte, [][]byte, error) {
	var comps [][]byte
	out := func(b []byte) error { comps = append(comps, bytes.Clone(b)); return nil }
	cut := func(r io.ReaderAt, s []repIXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) }
	r := bytes.NewReader(data)
	if strings.HasSuffix(file, ".dex") {
		f, e := repDXParse(r, int64(len(data)), repDXLimits{})
		if e != nil {
			return nil, nil, e
		}
		z, e := repDXEncodeAt(f, r, repDXStreamConfig{K0: k, Auto: a, TempDir: dir, Emit: out, Cut: cut})
		if e != nil {
			return nil, nil, e
		}
		return z.Meta, comps, nil
	}
	f, e := repCLParse(r, int64(len(data)), repCLLimits{})
	if e != nil {
		return nil, nil, e
	}
	z, e := repCLEncodeAt(f, r, repCLStreamConfig{K0: k, Auto: a, TempDir: dir, Emit: out, Cut: cut})
	if e != nil {
		return nil, nil, e
	}
	return z.Meta, comps, nil
}

func ma100Decode(file string, meta []byte, comps [][]byte) ([]byte, error) {
	if strings.HasSuffix(file, ".dex") {
		return repDXDecode(meta, comps)
	}
	return repCLDecode(meta, comps)
}
func TestMA100NativeManaged(t *testing.T) {
	dir := t.TempDir()
	for _, p := range ma100Files(t) {
		file := filepath.Base(p)
		data, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		for _, params := range [][2]int{{1, 0}, {2, 0}, {3, 0}, {4, 0}, {0, 12}, {0, 18}} {
			m, c, e := ma100Managed(file, data, dir, params[0], params[1])
			if e != nil {
				t.Fatal(p, params, e)
			}
			got, e := ma100Decode(file, m, c)
			if e != nil || !bytes.Equal(got, data) {
				t.Fatal("native exact", p, params, e)
			}
			hs := make([]string, len(c))
			for i, b := range c {
				sum := sha256.Sum256(b)
				hs[i] = hex.EncodeToString(sum[:])
			}
			t.Logf("native\t%s\t%d\t%d\t%d\t%x\t%x\t%s", file, params[0], params[1], len(c), sha256.Sum256(data), sha256.Sum256(m), strings.Join(hs, ","))
		}
	}
}
func BenchmarkMA100NativeManaged(b *testing.B) {
	dir := b.TempDir()
	for _, p := range ma100Files(b) {
		file := filepath.Base(p)
		data, e := os.ReadFile(p)
		if e != nil {
			b.Fatal(e)
		}
		m, c, e := ma100Managed(file, data, dir, 0, 12)
		if e != nil {
			b.Fatal(e)
		}
		b.Run("decode/"+file, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				z, e := ma100Decode(file, m, c)
				if e != nil {
					b.Fatal(e)
				}
				ma100Out = z
			}
		})
		b.Run("encode/"+file, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				z, _, e := ma100Managed(file, data, dir, 0, 12)
				if e != nil {
					b.Fatal(e)
				}
				ma100Out = z
			}
		})
	}
}

var ma100Class *repIXClassIndex

func BenchmarkMA100Class(b *testing.B) {
	for _, n := range []int{64, 4096, 65536} {
		for _, divisor := range []int{1, 8} {
			ids := ma100IDs(n, 0)
			hs := make([]int, n)
			for i := range hs {
				hs[i] = n*7 - i*7
				if divisor > 1 && i%divisor == 1 {
					ids[i] = ids[i-1]
				}
			}
			b.Run(fmt.Sprintf("build/%d/%d", n, divisor), func(b *testing.B) {
				b.ReportAllocs()
				for j := 0; j < b.N; j++ {
					ma100Class = repIXNewClassIndex(hs, ids, 2)
				}
			})
		}
	}
}
