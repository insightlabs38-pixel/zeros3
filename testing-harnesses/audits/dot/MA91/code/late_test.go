package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"testing"
)

type ma91LaterUnavailable struct {
	*bytes.Reader
	off int64
}

func (r ma91LaterUnavailable) ReadAt(p []byte, o int64) (int, error) {
	if o == r.off {
		return 0, io.EOF
	}
	return r.Reader.ReadAt(p, o)
}
func TestMA91LateProbeContract(t *testing.T) {
	src := ma91Bytes(t, "arrow-1024w-256rg-1idx-snappy.parquet")
	rd := bytes.NewReader(src)
	f, e := repPQOpen(rd, rd.Size(), repPQLimits{})
	if e != nil {
		t.Fatal(e)
	}
	var c *repPQChunk
	var retry int64
	for i := range f.RowGroups {
		for j := range f.RowGroups[i].Chunks {
			x := &f.RowGroups[i].Chunks[j]
			seen := 0
			e = f.Pages(rd, x, func(p *repPQPage, hdr []byte) error {
				if seen == 1 && p.Off+int64(len(hdr)) <= x.Start+512 {
					retry = p.Off
					c = x
				}
				seen++
				return nil
			})
			if e != nil {
				t.Fatal(e)
			}
			if c != nil {
				break
			}
		}
		if c != nil {
			break
		}
	}
	if c == nil {
		t.Fatal("none of the real chunks has two headers inside the old window")
	}
	count := 0
	e = f.Pages(ma91LaterUnavailable{rd, retry}, c, func(*repPQPage, []byte) error { count++; return nil })
	if os.Getenv("MA91_LOOKAHEAD") == "yes" {
		if e != nil || count < 2 {
			t.Fatal("previously read valid header was not reused", count, e)
		}
	} else if !errors.Is(e, io.ErrUnexpectedEOF) || count != 1 {
		t.Fatal("ordinary latest I/O failure did not propagate", count, e)
	}
	t.Logf("late ReadAt offset=%d firstWindowStart=%d callbacks=%d err=%v", retry, c.Start, count, e)
}
