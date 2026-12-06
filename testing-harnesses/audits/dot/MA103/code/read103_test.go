package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type ma103Tape struct {
	r            io.ReaderAt
	h            hash.Hash
	calls, bytes int64
}

func (m *ma103Tape) ReadAt(p []byte, o int64) (int, error) {
	var k [16]byte
	binary.LittleEndian.PutUint64(k[:8], uint64(o))
	binary.LittleEndian.PutUint64(k[8:], uint64(len(p)))
	m.h.Write(k[:])
	n, e := m.r.ReadAt(p, o)
	m.calls++
	m.bytes += int64(n)
	return n, e
}
func TestMA103GenericEncodeTrace(t *testing.T) {
	for _, f := range ma100Files(t) {
		if !strings.HasSuffix(f, ".dex") {
			continue
		}
		data, e := os.ReadFile(f)
		if e != nil {
			t.Fatal(e)
		}
		r := bytes.NewReader(data)
		parsed, e := repDXParse(r, int64(len(data)), repDXLimits{})
		if e != nil {
			t.Fatal(e)
		}
		m := &ma103Tape{r: r, h: sha256.New()}
		out := sha256.New()
		n := 0
		cfg := repDXStreamConfig{Auto: 12, TempDir: t.TempDir(),
			Cut:  func(r io.ReaderAt, s []repDXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) },
			Emit: func(b []byte) error { d := sha256.Sum256(b); out.Write(d[:]); n++; return nil },
		}
		rep, e := repDXEncodeAt(parsed, m, cfg)
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("generic\t%s\t%d\t%d\t%d\t%x\t%x\t%x", filepath.Base(f), m.calls, m.bytes, n, m.h.Sum(nil), sha256.Sum256(rep.Meta), out.Sum(nil))
	}
}
func BenchmarkMA103CompareWalkers(b *testing.B) {
	for _, f := range ma100Files(b) {
		name := filepath.Base(f)
		if !strings.Contains(name, "loop") && !strings.Contains(name, "calendar") && !strings.Contains(name, "kiss229-classes.dex") {
			continue
		}
		data, e := os.ReadFile(f)
		if e != nil {
			b.Fatal(e)
		}
		r := bytes.NewReader(data)
		parsed, e := repDXParse(r, int64(len(data)), repDXLimits{})
		if e != nil {
			b.Fatal(e)
		}
		dir := b.TempDir()
		for _, generic := range []bool{false, true} {
			b.Run(fmt.Sprintf("%s/generic=%v", name, generic), func(b *testing.B) {
				var view io.ReaderAt = r
				if generic {
					view = &ma103Tape{r: r, h: sha256.New()}
				}
				cfg := repDXStreamConfig{Auto: 12, TempDir: dir, Cut: func(r io.ReaderAt, s []repDXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) }, Emit: func([]byte) error { return nil }}
				b.ReportAllocs()
				for b.Loop() {
					z, e := repDXEncodeAt(parsed, view, cfg)
					if e != nil {
						b.Fatal(e)
					}
					ma100Out = z.Meta
				}
			})
		}
	}
}
