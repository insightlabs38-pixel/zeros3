package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/gob"
	"io"
	"os"
	"path/filepath"
	"testing"
)

var ma118Trace func(*repCLCtx, uint32)

type heap118 struct {
	Name      string
	Raw       []byte
	Put, Get  []uint32
	SourceSHA [32]byte
}

func TestMA118Capture(t *testing.T) {
	dst := os.Getenv("MA118_OUT")
	if dst == "" {
		t.Skip("set MA118_OUT")
	}
	if err := os.Mkdir(dst, 0700); err != nil {
		t.Fatal(err)
	}
	for _, f := range assets116(t) {
		st := f.f.Str
		if st.Off < 0 || st.Size < 0 || st.Off > int64(len(f.buf))-st.Size {
			t.Fatal(f.name, "heap extent")
		}
		x := heap118{Name: f.name, Raw: bytes.Clone(f.buf[st.Off : st.Off+st.Size]), SourceSHA: sha256.Sum256(f.buf)}
		dstq := &x.Put
		ma118Trace = func(_ *repCLCtx, off uint32) { *dstq = append(*dstq, off) }
		var parts [][]byte
		rep, e := repCLEncodeAt(f.f, bytes.NewReader(f.buf), repCLStreamConfig{Auto: 12, TempDir: t.TempDir(),
			Cut:  func(r io.ReaderAt, s []repIXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) },
			Emit: func(b []byte) error { parts = append(parts, bytes.Clone(b)); return nil },
		})
		if e != nil {
			t.Fatal(f.name, e)
		}
		dstq = &x.Get
		raw, e := repCLDecode(rep.Meta, parts)
		ma118Trace = nil
		if e != nil || !bytes.Equal(raw, f.buf) {
			t.Fatal(f.name, "native inverse")
		}
		var buf bytes.Buffer
		if e = gob.NewEncoder(&buf).Encode(x); e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(filepath.Join(dst, f.name+".gob"), buf.Bytes(), 0600); e != nil {
			t.Fatal(e)
		}
		var short16, short32, short64 int
		// Count actual resolved suffix work, including repeated offsets.
		var c = &repCLCtx{str: x.Raw}
		if e = c.prepareStringBounds(); e != nil {
			t.Fatal(e)
		}
		for _, a := range [][]uint32{x.Put, x.Get} {
			for _, off := range a {
				b := c.strAt(off)
				if c.err != nil {
					t.Fatal(f.name, c.err)
				}
				if len(b) < 16 {
					short16++
				}
				if len(b) < 32 {
					short32++
				}
				if len(b) < 64 {
					short64++
				}
			}
		}
		t.Logf("capture118\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%x\t%x\t%x",
			f.name, len(x.Raw), len(c.strEnds), len(x.Put), len(x.Get), short16, short32, short64, x.SourceSHA, sha256.Sum256(x.Raw), sha256.Sum256(buf.Bytes()))
	}
}
