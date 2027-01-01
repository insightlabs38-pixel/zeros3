package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func xzExternal(p []byte, args ...string) ([]byte, error) {
	c := exec.Command("xz", args...)
	c.Stdin = bytes.NewReader(p)
	return c.Output()
}
func checkReal(t *testing.T, wire, expected []byte) (int, int) {
	f, e := xzParse(wire, len(expected), 64<<20, 4096)
	if e != nil {
		t.Fatal(e)
	}
	var got []byte
	maxDict := 0
	for _, b := range f.blocks {
		data, e := xzExternal(wire[b.start:b.end], "--format=raw", fmt.Sprintf("--lzma2=dict=%d", b.dict), "-dc")
		if e != nil || len(data) != b.decoded || !xzCheck(f.kind, data, b.check) {
			t.Fatal("block output/check", e)
		}
		got = append(got, data...)
		maxDict = max(maxDict, b.dict)
	}
	if !bytes.Equal(got, expected) {
		t.Fatal("output identity")
	}
	return len(f.blocks), maxDict
}
func TestActualXZFrame(t *testing.T) {
	root := "/tmp/zs-n5-5254-restored/xz"
	count, blocks, dict := 0, 0, 0
	e := filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
		if e != nil || d.IsDir() || d.Name() == "attributes.json" {
			return e
		}
		b, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		if len(b) < 20 {
			return xzBad
		}
		b = b[20:]
		out, e := xzExternal(b, "-dc")
		if e != nil {
			return e
		}
		n, m := checkReal(t, b, out)
		count++
		blocks += n
		dict = max(dict, m)
		return nil
	})
	if e != nil || count != 347 {
		t.Fatal(count, e)
	}
	t.Logf("actual N5 chunks=%d blocks=%d maximum dictionary=%d", count, blocks, dict)
	source, e := os.ReadFile("../../owner251/zeros3.go")
	if e != nil {
		t.Fatal(e)
	}
	source = source[:min(len(source), 2<<20)]
	for _, kind := range []string{"none", "crc32", "crc64", "sha256"} {
		wire, e := xzExternal(source, "-3", "--check="+kind, "--block-size=262144", "-c")
		if e != nil {
			t.Fatal(e)
		}
		n, m := checkReal(t, wire, source)
		t.Logf("%s real source bytes=%d wire=%d blocks=%d dictionary=%d", kind, len(source), len(wire), n, m)
	}
}
