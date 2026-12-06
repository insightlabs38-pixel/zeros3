package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestLR62CaptureSpool(t *testing.T) {
	dir := os.Getenv("LR62_TAPES")
	if dir == "" {
		t.Skip("set LR62_TAPES")
	}
	for _, p := range ma100Files(t) {
		name := filepath.Base(p)
		raw, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		path := filepath.Join(dir, name+".tape")
		f, e := os.Create(path)
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.New()
		w := bufio.NewWriterSize(io.MultiWriter(f, h), 128<<10)
		var count, physical, deltabytes, lenbytes, nWide, nEmpty int64
		var prev int64 = -1
		var bad error
		lr62Observe = func(pos int64, stream, class uint8, b []byte) {
			if bad != nil {
				return
			}
			var row [14]byte
			binary.LittleEndian.PutUint64(row[:8], uint64(pos))
			row[8] = stream
			row[9] = class
			binary.LittleEndian.PutUint32(row[10:], uint32(len(b)))
			if _, bad = w.Write(row[:]); bad != nil {
				return
			}
			if _, bad = w.Write(b); bad != nil {
				return
			}
			step := uint64(pos) - uint64(max(0, prev))
			deltabytes += int64(repSSuvLen(step))
			lenbytes += int64(repSSuvLen(uint64(len(b))))
			if stream >= 8 || class >= 16 {
				nWide++
			}
			if len(b) == 0 {
				nEmpty++
			}
			physical += int64(14 + len(b))
			count++
			prev = pos
		}
		meta, components, e := ma100Managed(name, raw, t.TempDir(), 0, 12)
		lr62Observe = nil
		if e != nil || bad != nil {
			f.Close()
			t.Fatalf("capture %s: %v/%v", name, e, bad)
		}
		if e = w.Flush(); e != nil {
			t.Fatal(e)
		}
		if e = f.Close(); e != nil {
			t.Fatal(e)
		}
		replay, e := ma100Decode(name, meta, components)
		if e != nil || sha256.Sum256(raw) != sha256.Sum256(replay) {
			t.Fatalf("native %s: %v", name, e)
		}
		t.Logf("tape62\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%x\t%x", name, count, physical, deltabytes, lenbytes, nWide, nEmpty, sha256.Sum256(raw), h.Sum(nil))
	}
}
