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

var lr69Observe func(*repCLCtx, *repCLSlot, bool, int)
var lr69Build func(*repIXClassIndex, int64)

type dir69 struct {
	Bytes, Rows int
	BuildNS     int64
	Space       byte
}

type visit69 struct {
	ID    uint32
	Phase uint16
	Route uint16
}

type tape69 struct {
	Name           string
	Original, Meta [32]byte
	Dirs           []dir69
	Calls          []visit69
}

func active69(c *repCLCtx, s *repCLSlot, all bool) *repIXClassIndex {
	switch s.Sp {
	case repCLSpStr:
		return c.strIdx
	case repCLSpGuid:
		return c.guidIdx
	case repCLSpUS:
		return c.usIdx
	case repCLSpBlob:
		if all {
			return c.blobAll
		}
		return c.blobPre
	case repCLSpRow:
		return c.rowIdx[[2]int{int(s.Set), int(s.Self)}]
	}
	return nil
}

func TestLR69Capture(t *testing.T) {
	folder := os.Getenv("LR69_OUT")
	if folder == "" {
		t.Skip("set LR69_OUT")
	}
	if e := os.Mkdir(folder, 0700); e != nil {
		t.Fatal(e)
	}
	for _, x := range assets116(t) {
		out := tape69{Name: x.name, Original: sha256.Sum256(x.buf)}
		var parts [][]byte
		rep, err := repCLEncodeAt(x.f, bytes.NewReader(x.buf), repCLStreamConfig{Auto: 12, TempDir: t.TempDir(),
			Cut:  func(r io.ReaderAt, ss []repIXSec) ([]int, error) { return repMCUnitCutAt(r, ss, 4096) },
			Emit: func(c []byte) error { parts = append(parts, bytes.Clone(c)); return nil },
		})
		if err != nil {
			t.Fatal(x.name, err)
		}
		out.Meta = sha256.Sum256(rep.Meta)
		var ids = map[*repIXClassIndex]uint32{}
		var nanos = map[*repIXClassIndex]int64{}
		lr69Build = func(ix *repIXClassIndex, ns int64) { nanos[ix] = ns }
		lr69Observe = func(c *repCLCtx, s *repCLSlot, all bool, phase int) {
			ix := active69(c, s, all)
			if ix == nil || phase > 65535 {
				t.Fatal(x.name, "missing active directory", s.Sp, phase)
			}
			id, found := ids[ix]
			if !found {
				if nanos[ix] <= 0 {
					t.Fatal(x.name, "unrecorded build", s.Sp)
				}
				id = uint32(len(out.Dirs))
				ids[ix] = id
				out.Dirs = append(out.Dirs, dir69{live116(ix), len(ix.members), nanos[ix], byte(s.Sp)})
			}
			v := uint16(s.Set)<<7 | uint16(s.Self+1)
			if all {
				v |= 1 << 15
			}
			out.Calls = append(out.Calls, visit69{id, uint16(phase), v})
		}
		raw, err := repCLDecode(rep.Meta, parts)
		lr69Observe, lr69Build = nil, nil
		if err != nil || !bytes.Equal(raw, x.buf) {
			t.Fatal(x.name, err)
		}
		if len(out.Calls) == 0 {
			t.Fatal(x.name, "empty trace")
		}
		var b bytes.Buffer
		if err = gob.NewEncoder(&b).Encode(out); err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(folder, x.name+".gob"), b.Bytes(), 0600); err != nil {
			t.Fatal(err)
		}
		peak := 0
		for _, d := range out.Dirs {
			peak += d.Bytes
		}
		t.Logf("capture69\t%s\t%d\t%d\t%d\t%d\t%x\t%x\t%x", x.name, len(out.Dirs), len(out.Calls), out.Calls[len(out.Calls)-1].Phase, peak, out.Original, out.Meta, sha256.Sum256(b.Bytes()))
	}
}
