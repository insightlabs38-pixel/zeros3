package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/gob"
	"io"
	"os"
	"path/filepath"
	"testing"
)

var hook71 func(*repCLSlot, repIXIdentity, uint32, uint64, *repCLbodyGeom)

type sample71 struct {
	ID                      [32]byte
	Row, Actual, Pred       uint32
	Code                    uint64
	Pos, BodyStart, BodyEnd int64
	Resolved                bool
}
type file71 struct {
	Name      string
	SourceSHA [32]byte
	Size      int
	Methods   []sample71
}

func TestLR71Capture(t *testing.T) {
	dst := os.Getenv("LR71_METHODS")
	if dst == "" {
		t.Skip("set LR71_METHODS")
	}
	if e := os.Mkdir(dst, 0700); e != nil {
		t.Fatal(e)
	}
	for _, a := range assets116(t) {
		x := file71{Name: a.name, SourceSHA: sha256.Sum256(a.buf), Size: len(a.buf)}
		hook71 = func(s *repCLSlot, key repIXIdentity, p uint32, code uint64, b *repCLbodyGeom) {
			if s.Len != 4 || s.Row == 0 || s.Off < 0 || s.Off > int64(len(a.buf))-4 || binary.LittleEndian.Uint32(a.buf[s.Off:]) != s.Val {
				t.Fatal(a.name, s)
			}
			z := sample71{ID: key, Row: s.Row, Actual: s.Val, Pred: p, Code: code, Pos: s.Off}
			if b != nil && !b.Opaque {
				z.BodyStart, z.BodyEnd, z.Resolved = b.Off, b.End, true
			}
			x.Methods = append(x.Methods, z)
		}
		var chunks [][]byte
		r, e := repCLEncodeAt(a.f, bytes.NewReader(a.buf), repCLStreamConfig{Auto: 12, TempDir: t.TempDir(),
			Cut: func(r io.ReaderAt, s []repIXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) }, Emit: func(b []byte) error { chunks = append(chunks, bytes.Clone(b)); return nil }})
		hook71 = nil
		if e != nil {
			t.Fatal(a.name, e)
		}
		back, e := repCLDecode(r.Meta, chunks)
		if e != nil || !bytes.Equal(back, a.buf) {
			t.Fatal(a.name, "native inverse", e)
		}
		totals := [3]int{}
		opaque, width, distinct := 0, 0, map[uint32]bool{}
		for i, z := range x.Methods {
			if z.Row != uint32(i+1) {
				t.Fatal(a.name, "non-row method walk", z.Row, i)
			}
			v := z.Code >> 1
			if v == 1 {
				totals[1]++
				if z.Actual != 0 {
					t.Fatal(a.name, "null code")
				}
			} else {
				q := int64(z.Pred)
				if v == 0 {
					totals[0]++
				} else {
					totals[2]++
					q += repCLunzz(v - 2)
				}
				if q != int64(z.Actual) || ((z.Code&1) != 0) == z.Resolved {
					t.Fatal(a.name, "predictor reconstruction", z)
				}
				if z.Code&1 != 0 {
					opaque++
				}
				distinct[z.Actual] = true
			}
			width += len(binary.AppendUvarint(nil, z.Code))
		}
		if totals != r.Stats.RVA || len(x.Methods) != int(a.f.Rows(repCLTMethodDef)) {
			t.Fatal(a.name, "RVA matrix", totals, r.Stats.RVA)
		}
		f, e := os.OpenFile(filepath.Join(dst, a.name+".gob"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e != nil {
			t.Fatal(e)
		}
		w := bufio.NewWriter(f)
		e = gob.NewEncoder(w).Encode(x)
		if e2 := w.Flush(); e == nil {
			e = e2
		}
		if e2 := f.Close(); e == nil {
			e = e2
		}
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("CAPTURE71\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%x", x.Name, x.Size, len(x.Methods), totals[0], totals[1], totals[2], opaque, len(distinct), width, x.SourceSHA)
	}
}
