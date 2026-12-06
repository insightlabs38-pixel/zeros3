package main

import (
	"bytes"
	"io"
	"os"
	"testing"
	"time"
)

type count124Reader struct {
	file   io.ReaderAt
	calls  int
	offset int64
	bytes  int
}

func (r *count124Reader) ReadAt(p []byte, off int64) (int, error) {
	r.calls++
	r.offset = off
	r.bytes += len(p)
	return r.file.ReadAt(p, off)
}

func TestMA124ExternalReader(t *testing.T) {
	for _, native := range []bool{false, true} {
		f := packed124(t, native, 15, 5, true)
		b, e := os.Open(f.path)
		if e != nil {
			t.Fatal(e)
		}
		r := &count124Reader{file: b}
		first, last := 0, 2
		o, n := int64(111), int64(81920)
		got, at, e := f.st.decodeSpan(f.sum, f.loc, f.block, o, o+n, r, time.Time{}, nil)
		b.Close()
		start := f.block.offs[first]
		end := f.block.offs[last] + int(f.block.lens[last]&^packBlockRaw)
		if e != nil || at != 0 || len(got) != 3<<15 || !bytes.Equal(got, f.src[:len(got)]) || r.calls != 1 || r.offset != int64(f.loc.off)+int64(start) || r.bytes != end-start {
			t.Fatalf("native=%t at=%d len=%d ReaderAt=(%d,%d,%d) error=%v", native, at, len(got), r.calls, r.offset, r.bytes, e)
		}
	}
}
