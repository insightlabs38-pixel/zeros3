package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestLR178LZRCOperationMix(t *testing.T) {
	read := func(path string) []byte {
		b, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		return b[:min(128<<10, len(b))]
	}
	random := make([]byte, 128<<10)
	r := rand.New(rand.NewSource(178))
	_, _ = r.Read(random)
	seg := append([]byte(nil), random[:32<<10]...)
	for i := 0; i < 193; i++ {
		k := r.Intn((32 << 10) - 113)
		seg = append(seg, random[k:k+113]...)
	}
	inputs := []struct {
		label      string
		body, dict []byte
	}{
		{"zero", make([]byte, 128<<10), nil},
		{"random", random, nil},
		{"engine", read("zeros3.go"), nil},
		{"go-tool", read(filepath.Join(runtime.GOROOT(), "bin", "go")), nil},
		{"go-runtime", read(filepath.Join(runtime.GOROOT(), "src", "runtime", "proc.go")), nil},
		{"parquet", read("testdata/p7/pa_lz4_raw.parquet"), nil},
		{"sst", read("testdata/p7/rocksdb_lz4_small.sst"), nil},
		{"patch", seg, nil},
		{"dictionary", seg[32<<10:], random[:32<<10]},
	}
	for _, x := range inputs {
		e := newLZRCEncoder()
		e.setDict(x.dict, nil)
		enc, ok := e.encodeBlock(nil, x.body, len(x.body)*2+128)
		if !ok {
			t.Fatal(x.label, "encode")
		}
		got := make([]byte, len(x.dict)+len(x.body))
		copy(got, x.dict)
		want := bytes.Clone(got)
		var m0, m1 lzrcModel
		m0.reset()
		m1.reset()
		lr178Global = lr178Geometry{}
		if e := lr178Decode(got, len(x.dict), enc, &m0); e != nil {
			t.Fatal(x.label, e)
		}
		if e := lzrcDecode(want, len(x.dict), enc, &m1); e != nil || m0 != m1 || !bytes.Equal(got, want) || !bytes.Equal(x.body, got[len(x.dict):]) {
			t.Fatal(x.label, e)
		}
		g := lr178Global
		if g.literals+g.short+g.copyBytes != len(x.body) {
			t.Fatal("geometry totals", x.label, g)
		}
		fmt.Printf("LR178 %s %d %d %x %d %d %d %d %d %d %d %d %d %d\n", x.label, len(x.body), len(enc), sha256.Sum256(x.body), g.directCalls, g.directBits, g.treeCalls, g.treeBits, g.reverseCalls, g.reverseBits, g.literals, g.short, g.matches, g.copyBytes)
	}
}
