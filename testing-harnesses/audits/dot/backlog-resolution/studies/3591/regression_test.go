package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestBacklogNativeLZMA2Reuse3591(t *testing.T) {
	var rows []struct {
		Name, Path string
		Raw        int64
		RawSHA     string `json:"raw_sha"`
		Blocks     []struct {
			Offset, Header, Coded int64
			RawSize               int64 `json:"raw_size"`
			Dictionary            int
			RawSHA                string `json:"raw_sha"`
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3559/out/result.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	type metrics struct {
		Wall  time.Duration
		Alloc uint64
		Peak  int
	}
	for _, x := range rows {
		f, e := os.Open(x.Path)
		if e != nil {
			t.Fatal(e)
		}
		run := func(mode int) metrics {
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			start := time.Now()
			whole := sha256.New()
			var peak int
			var scratch backlogLZMA2Workspace3591
			for _, q := range x.Blocks {
				h := sha256.New()
				var z LZMA2StreamReceipt3560
				var e error
				switch mode {
				case 0:
					wire := make([]byte, q.Coded)
					if _, e = f.ReadAt(wire, q.Offset+q.Header); e == nil {
						var raw []byte
						raw, e = backlogLZMA2Default3522(wire, int(q.RawSize), q.Dictionary)
						h.Write(raw)
						whole.Write(raw)
					}
				case 1:
					z, e = backlogLZMA2Stream3560(io.NewSectionReader(f, q.Offset+q.Header, q.Coded), io.MultiWriter(h, whole), q.RawSize, q.Dictionary)
				case 2:
					z, e = scratch.decode(io.NewSectionReader(f, q.Offset+q.Header, q.Coded), io.MultiWriter(h, whole), q.RawSize, q.Dictionary)
				case 3:
					z, e = scratch.decodeAdaptive3596(io.NewSectionReader(f, q.Offset+q.Header, q.Coded), io.MultiWriter(h, whole), q.RawSize, q.Dictionary)
				}
				if e != nil || fmt.Sprintf("%x", h.Sum(nil)) != q.RawSHA {
					t.Fatal(x.Name, mode, e)
				}
				if mode != 0 {
					if z.Decoded != q.RawSize || z.WindowCap > q.Dictionary+3+(4<<20) {
						t.Fatal("bounded stream", z)
					}
					peak = max(peak, z.WindowCap)
				}
			}
			if fmt.Sprintf("%x", whole.Sum(nil)) != x.RawSHA {
				t.Fatal("whole exact")
			}
			runtime.ReadMemStats(&b)
			return metrics{time.Since(start), b.TotalAlloc - a.TotalAlloc, peak}
		}
		var all [4][2]metrics
		for round := 0; round < 2; round++ {
			for i := 0; i < 4; i++ {
				mode := i
				if round == 1 {
					mode = 3 - i
				}
				all[mode][round] = run(mode)
			}
		}
		// Reuse after intentional truncated input and a subsequent complete actual payload.
		q := x.Blocks[0]
		var scratch backlogLZMA2Workspace3591
		if _, e = scratch.decodeAdaptive3596(io.NewSectionReader(f, q.Offset+q.Header, q.Coded-1), io.Discard, q.RawSize, q.Dictionary); e == nil {
			t.Fatal("missing raw stage end")
		}
		h := sha256.New()
		z, e := scratch.decodeAdaptive3596(io.NewSectionReader(f, q.Offset+q.Header, q.Coded), h, q.RawSize, q.Dictionary)
		if e != nil || z.Decoded != q.RawSize || fmt.Sprintf("%x", h.Sum(nil)) != q.RawSHA {
			t.Fatal("post-error clean decode", e)
		}
		if _, e = scratch.decodeAdaptive3596(bytes.NewReader([]byte{0}), io.Discard, 0, 4096); e != nil || cap(scratch.win) > 4096+3+(4<<20) {
			t.Fatal("smaller dictionary bound", e)
		}
		f.Close()
		t.Logf("actual %s blocks=%d logical=%d stock=%+v rolling=%+v reused=%+v adaptive=%+v", x.Name, len(x.Blocks), x.Raw, all[0], all[1], all[2], all[3])
	}
}
