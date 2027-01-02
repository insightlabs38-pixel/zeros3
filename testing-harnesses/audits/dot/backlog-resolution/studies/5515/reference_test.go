package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

const cap5515 = int64(2 << 20)

func stock5515(r io.ReaderAt, n int64) ([]byte, error) {
	return io.ReadAll(io.NewSectionReader(r, 0, n))
}
func exact5515(r io.ReaderAt, n int64) ([]byte, error) {
	if n < 0 || n > cap5515 {
		return stock5515(r, n)
	}
	b := make([]byte, int(n))
	reader := io.NewSectionReader(r, 0, n)
	off := 0
	for off < len(b) {
		got, e := reader.Read(b[off:])
		off += got
		if e == io.EOF {
			return b[:off], nil
		}
		if e != nil {
			return b[:off], e
		}
	}
	return b, nil
}

var marker5515 = errors.New("independent reader error")

type fault5515 struct {
	b     []byte
	stop  int
	kind  int
	chunk int
}

func (f fault5515) ReadAt(p []byte, off int64) (int, error) {
	if off >= int64(f.stop) {
		if f.kind == 1 {
			return 0, marker5515
		}
		return 0, io.EOF
	}
	n := min(len(p), f.stop-int(off))
	if f.chunk > 0 && n > f.chunk {
		n = f.chunk
	}
	got := copy(p[:n], f.b[off:])
	if int(off)+got >= f.stop {
		if f.kind == 1 {
			return got, marker5515
		}
		if got < len(p) {
			return got, io.EOF
		}
	}
	return got, nil
}
func TestKnownSectionRead5515(t *testing.T) {
	root := os.Getenv("ZS_ROOT5515")
	files := []string{"studies/5486/out/dir0.carrier", "studies/5506/out/degree0.carrier", "studies/5507/out/shared0.carrier", "fixtures/pypi4979/events.jsonl.gz"}
	for _, rel := range files {
		p := filepath.Join(root, rel)
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		f, e := os.Open(p)
		if e != nil {
			t.Fatal(e)
		}
		for _, n := range []int64{0, 1, 63, 4096, 196624, 1 << 20, int64(len(b)), int64(len(b)) + 127} {
			for _, kind := range []int{0, 1} {
				for _, delta := range []int{0, 1, 37, 4096} {
					stop := min(len(b), max(0, int(n)-delta))
					for _, chunk := range []int{0, 17, 4096} {
						r := fault5515{b, stop, kind, chunk}
						a, ae := stock5515(r, n)
						c, ce := exact5515(r, n)
						if !bytes.Equal(a, c) || !errors.Is(ae, ce) || !errors.Is(ce, ae) {
							t.Fatal(rel, n, stop, kind, chunk, len(a), len(c), ae, ce)
						}
					}
				}
			}
			a, ae := stock5515(f, n)
			c, ce := exact5515(f, n)
			if !bytes.Equal(a, c) || !errors.Is(ae, ce) || !errors.Is(ce, ae) {
				t.Fatal(rel, n, ae, ce)
			}
		}
		for _, shape := range []int64{16, 4096, 196624, 1 << 20, int64(len(b))} {
			if shape > int64(len(b)) {
				continue
			}
			for _, memory := range []bool{false, true} {
				var r io.ReaderAt = f
				if memory {
					r = bytes.NewReader(b)
				}
				for rep := 0; rep < 4; rep++ {
					for turn := 0; turn < 2; turn++ {
						v := (rep + turn) % 2
						runtime.GC()
						var m0, m1 runtime.MemStats
						runtime.ReadMemStats(&m0)
						st := time.Now()
						for i := 0; i < 16; i++ {
							var p []byte
							var e error
							if v == 0 {
								p, e = stock5515(r, shape)
							} else {
								p, e = exact5515(r, shape)
							}
							if e != nil || len(p) != int(shape) {
								t.Fatal(e, len(p))
							}
							runtime.KeepAlive(p)
						}
						ns := time.Since(st).Nanoseconds() / 16
						runtime.ReadMemStats(&m1)
						fmt.Printf("file%s length%d memory%v repeat%d variant%d ns%d alloc%d\n", filepath.Base(rel), shape, memory, rep, v, ns, (m1.TotalAlloc-m0.TotalAlloc)/16)
					}
				}
			}
		}
		f.Close()
	}
}
