package main

import (
	"bytes"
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
