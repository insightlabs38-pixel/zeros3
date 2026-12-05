package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMA82AdditionalFrameFlags(t *testing.T) {
	dir := os.Getenv("MA82_EXTRA")
	read := func(n string) []byte {
		v, e := os.ReadFile(filepath.Join(dir, n))
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	n := 0
	for _, r := range strings.Split(strings.TrimSpace(string(read("extra.tsv"))), "\n") {
		a := strings.Split(r, "\t")
		v, p := read(a[0]), read(a[1])
		plain, rec, s, e := hcLz4z3AnalyzeFrames(v, hcLz4z3Limits{})
		if e != nil || !bytes.Equal(plain, p) {
			t.Fatalf("flag input %s %v", a[0], e)
		}
		var out bytes.Buffer
		if e = hcLz4z3ReplayFrames(&out, rec, bytes.NewReader(plain), hcLz4z3Limits{}); e != nil || !bytes.Equal(out.Bytes(), v) {
			t.Fatalf("flag replay %s %v", a[0], e)
		}
		fmt.Printf("receipt\t%s\t%d\t%d\t%x\n", a[0], s.Blocks, s.Stored, sha256.Sum256(rec))
		n++
	}
	fmt.Printf("additional frames %d\n", n)
}
