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

type ma91ShapeReader struct {
	*bytes.Reader
	edge        int64
	short, long int
}

func (r *ma91ShapeReader) ReadAt(p []byte, o int64) (int, error) {
	n := int64(len(p))
	if n == r.edge-o || n == 512 || n == 2048 || n == 8192 || n == 32768 || n == 131072 || n == 524288 || n == 1<<20 {
		return r.Reader.ReadAt(p, o)
	}
	if n < 512 {
		r.short++
	} else {
		r.long++
	}
	return 0, io.EOF
}
func TestMA91OriginalReadShapes(t *testing.T) {
	data := ma91Bytes(t, "go-long-header-snappy.parquet")
	reader := bytes.NewReader(data)
	f, e := repPQOpen(reader, reader.Size(), repPQLimits{})
	if e != nil {
		t.Fatal(e)
	}
	var short, long int
	for i := range f.RowGroups {
		c := &f.RowGroups[i].Chunks[0]
		a := &ma91ShapeReader{Reader: reader, edge: c.End}
		has := 0
		e = f.Pages(a, c, func(p *repPQPage, h []byte) error { has++; return nil })
		if e != nil || has == 0 {
			t.Fatal("retry of original 512-byte shape did not preserve a valid reader", e)
		}
		short += a.short
		long += a.long
	}
	if os.Getenv("MA91_ADAPT_CANDIDATE") == "yes" && (short == 0 || long == 0) {
		t.Fatal("did not exercise both smaller and larger probe fallback", short, long)
	}
	t.Logf("original read shape fallback exercised short=%d long=%d", short, long)
}
