package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogNativeMumblingBuilder3833(t *testing.T) {
	type fixture struct {
		Name        string
		Cardinality int
		Ref         string `json:"reference_sha"`
		Positions   string `json:"position_sha"`
	}
	var rows []fixture
	d, e := os.ReadFile("/tmp/zs-resume/studies/3751/out/producer.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(d, &rows); e != nil {
		t.Fatal(e)
	}
	var wide []fixture
	d, e = os.ReadFile("/tmp/zs-resume/studies/3829/out/wide-producers.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(d, &wide); e != nil {
		t.Fatal(e)
	}
	rows = append(rows, wide...)
	if len(rows) != 35 {
		t.Fatal("actual fixtures")
	}
	ctx := context.Background()
	positions, encoded := 0, 0
	for _, x := range rows {
		dir := filepath.Join("/workspace/scratch/59970b1bf780/zs-mumbling3751", x.Name)
		if strings.HasSuffix(x.Name, "wide-wire") {
			dir = filepath.Join("/workspace/scratch/59970b1bf780/zs-mumbling-offset3829", x.Name)
		}
		official, e := os.ReadFile(filepath.Join(dir, "official.bin"))
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(official)) != x.Ref {
			t.Fatal("actual official bytes")
		}
		f, e := os.Open(filepath.Join(dir, "positions.bin"))
		if e != nil {
			t.Fatal(e)
		}
		b, e := NewMumblingBitmapBuilder(ctx)
		if e != nil {
			t.Fatal(e)
		}
		var buf [64 << 10]byte
		h := sha256.New()
		n := 0
		for {
			m, e := io.ReadFull(f, buf[:])
			if e != nil && e != io.EOF && e != io.ErrUnexpectedEOF {
				t.Fatal(e)
			}
			if m%4 != 0 {
				t.Fatal("source position length")
			}
			h.Write(buf[:m])
			for i := 0; i < m; i += 4 {
				if e = b.Add(int(binary.LittleEndian.Uint32(buf[i:]))); e != nil {
					t.Fatal(e)
				}
				n++
			}
			if m < len(buf) {
				break
			}
		}
		if e = f.Close(); e != nil {
			t.Fatal(e)
		}
		if n != x.Cardinality || fmt.Sprintf("%x", h.Sum(nil)) != x.Positions {
			t.Fatal("actual positions")
		}
		got, e := b.Finish()
		if e != nil || !bytes.Equal(got, official) {
			t.Fatal("official exact stream", x.Name, len(got), len(official), e)
		}
		if another, e := b.Finish(); e == nil || another != nil {
			t.Fatal("finish twice")
		}
		if e = b.Add(0); e == nil {
			t.Fatal("add after finish")
		}
		q, e := OpenMumblingBitmap(ctx, got)
		if e != nil || q.Cardinality() != n {
			t.Fatal("exact readback")
		}
		positions += n
		encoded += len(got)
	}
	for _, bad := range [][]int{{-1}, {mumblingPositionLimit}, {1, 1}, {256, 2}, {0, -1, 2}} {
		b, e := NewMumblingBitmapBuilder(ctx)
		if e != nil {
			t.Fatal(e)
		}
		for _, p := range bad {
			_ = b.Add(p)
		}
		if e = b.Add(999); e == nil {
			t.Fatal("sticky failure")
		}
		if w, e := b.Finish(); e == nil || w != nil {
			t.Fatal("partial publish")
		}
	}
	c, stop := context.WithCancel(ctx)
	b, e := NewMumblingBitmapBuilder(c)
	if e != nil {
		t.Fatal(e)
	}
	if e = b.Add(0); e != nil {
		t.Fatal(e)
	}
	stop()
	if e = b.Add(1); !errors.Is(e, context.Canceled) {
		t.Fatal("cancel", e)
	}
	if q, e := b.Finish(); e == nil || q != nil {
		t.Fatal("canceled finish")
	}
	if _, e = NewMumblingBitmapBuilder(nil); e == nil {
		t.Fatal("nil context")
	}
	var nilBuilder *MumblingBitmapBuilder
	if e = nilBuilder.Add(0); e == nil {
		t.Fatal("nil add")
	}
	if _, e = nilBuilder.Finish(); e == nil {
		t.Fatal("nil finish")
	}
	t.Logf("actual %d official canonical streamed fixtures, %d positions, %d encoded bytes, no expanded position list", len(rows), positions, encoded)
}
