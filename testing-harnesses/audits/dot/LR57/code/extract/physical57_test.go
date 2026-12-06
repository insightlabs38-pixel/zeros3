package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestLR57PhysicalS2(t *testing.T) {
	root := os.Getenv("LR57_PHYSICAL")
	fs, e := filepath.Glob(filepath.Join(root, "*.parquet"))
	if e != nil || len(fs) == 0 {
		t.Fatal(fs, e)
	}
	t.Setenv("MA96_ASSETS", root)
	for j, f := range fs {
		k := filepath.Base(f)
		pages := ma96Pages(t, k)
		if len(pages) == 0 {
			t.Fatal(k, "no native compressed pages")
		}
		for i, s := range pages {
			lr57Put(t, "physical_s2", fmt.Sprintf("%02d-%04d", j, i), s.packed)
		}
		file := ma96Read(t, k)
		lims := repPQLimits{Hard: true}.norm()
		mem := map[repPQID][]byte{}
		comp := map[int]int{}
		w, _, stat, e := repPQEncode(bytes.NewReader(file), int64(len(file)), repPQOptions{Limits: lims, ColumnClasses: true}, func(role string, id repPQID, p []byte) error {
			if sha256.Sum256(p) != id {
				t.Fatal("member digest")
			}
			mem[id] = bytes.Clone(p)
			if role == "crec" {
				comp[len(p)]++
			}
			return nil
		})
		if e != nil {
			t.Fatal("native encode", k, e)
		}
		get := func(id repPQID) ([]byte, error) {
			p, ok := mem[id]
			if !ok {
				return nil, io.EOF
			}
			return p, nil
		}
		native := bytes.Buffer{}
		if e = repPQDecode(&native, w, get, lims); e != nil || !bytes.Equal(native.Bytes(), file) {
			t.Fatal(k, "native exact decode", e)
		}
		h := sha256.New()
		for _, o := range []int{0, 41, 4093, len(file) / 3, len(file) / 2, len(file) - 4097, len(file) - 33, len(file)} {
			n := min(4096, len(file)-o)
			native.Reset()
			if _, e = repPQDecodeRange(&native, w, get, int64(o), int64(n), lims); e != nil || !bytes.Equal(native.Bytes(), file[o:o+n]) {
				t.Fatal(k, o, e)
			}
			h.Write(native.Bytes())
		}
		fmt.Printf("physical\t%s\t%d\t%d\t%d\t%d\t%x\t%x\n", k, len(pages), stat.CompPages["snappy-explicit"], len(comp), stat.CompRecBytes, sha256.Sum256(w), h.Sum(nil))
	}
}
