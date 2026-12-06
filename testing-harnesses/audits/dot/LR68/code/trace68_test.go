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

var lr68Observe func(*repIXPrefixIndex, uint32)

type traceSet68 struct {
	K0  int
	IDs []repIXIdentity
}
type trace68 struct {
	Image                  string
	SourceSHA, ManifestSHA [32]byte
	Sets                   []traceSet68
	Calls                  []uint64 // upper word index, lower word ordinal, preserving global order
	Dropped, Outside       int
}

func TestLR68NativeTrace(t *testing.T) {
	root := os.Getenv("LR68_TRACE_OUT")
	if root == "" {
		t.Skip("set LR68_TRACE_OUT")
	}
	if e := os.Mkdir(root, 0700); e != nil {
		t.Fatal("trace directory must be fresh", e)
	}
	for _, a := range assets116(t) {
		v := trace68{Image: a.name, SourceSHA: sha256.Sum256(a.buf)}
		var track = map[*repIXPrefixIndex]uint32{}
		byteBudget := 0
		lr68Observe = func(ix *repIXPrefixIndex, id uint32) {
			if len(ix.ids) < 128 {
				v.Outside++
				return
			}
			if len(v.Calls) >= 1<<20 {
				v.Dropped++
				return
			}
			j, ok := track[ix]
			if !ok {
				size := 32 * len(ix.ids)
				if size > 48<<20-byteBudget {
					v.Dropped++
					return
				}
				byteBudget += size
				j = uint32(len(v.Sets))
				track[ix] = j
				v.Sets = append(v.Sets, traceSet68{ix.k0, append([]repIXIdentity(nil), ix.ids...)})
			}
			v.Calls = append(v.Calls, uint64(j)<<32|uint64(id))
		}
		var components [][]byte
		rep, e := repCLEncodeAt(a.f, bytes.NewReader(a.buf), repCLStreamConfig{Auto: 12, TempDir: t.TempDir(),
			Cut:  func(r io.ReaderAt, s []repIXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) },
			Emit: func(c []byte) error { components = append(components, bytes.Clone(c)); return nil },
		})
		lr68Observe = nil
		if e != nil {
			t.Fatal(a.name, e)
		}
		raw, e := repCLDecode(rep.Meta, components)
		if e != nil || !bytes.Equal(raw, a.buf) {
			t.Fatal(a.name, "native inverse mismatch", e)
		}
		v.ManifestSHA = sha256.Sum256(rep.Meta)
		var data bytes.Buffer
		if e = gob.NewEncoder(&data).Encode(v); e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(filepath.Join(root, a.name+".gob"), data.Bytes(), 0600); e != nil {
			t.Fatal(e)
		}
		t.Logf("trace68\t%s\t%d\t%d\t%d\t%d\t%d\t%x\t%x\t%x",
			a.name, len(v.Sets), len(v.Calls), v.Dropped, v.Outside, byteBudget/32, v.SourceSHA, v.ManifestSHA, sha256.Sum256(data.Bytes()))
	}
}
