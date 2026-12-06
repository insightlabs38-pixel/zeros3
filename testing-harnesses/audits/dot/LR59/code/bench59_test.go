package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

var lr59Black [32]byte

func BenchmarkLR59HashKernel(b *testing.B) {
	for _, path := range lr59LocalDex(b) {
		_, _, view, meter, ext := lr59Extract(b, path)
		f, e := os.Open(path)
		if e != nil {
			b.Fatal(e)
		}
		b.Cleanup(func() { f.Close() })
		out := make([][32]byte, len(ext))
		for _, physical := range []bool{false, true} {
			prior := meter.ReaderAt
			if physical {
				meter.ReaderAt = f
			}
			for _, g := range []int{0, 4096, 32768, 65536} {
				name := fmt.Sprintf("%s/file=%v/group=%d", filepath.Base(path), physical, g)
				b.Run(name, func(b *testing.B) {
					b.ReportAllocs()
					scratch := make([]byte, 64<<10)
					h := sha256.New()
					var sec io.SectionReader
					for b.Loop() {
						if g == 0 {
							for i, x := range ext {
								h.Reset()
								h.Write([]byte{'O', byte(x.tag), byte(x.tag >> 8)})
								sec = *io.NewSectionReader(view, x.off, x.n)
								if _, e := io.CopyBuffer(h, &sec, scratch); e != nil {
									b.Fatal(e)
								}
								h.Sum(out[i][:0])
							}
						} else {
							if _, e := lr59Batch(view, ext, g, 8, out); e != nil {
								b.Fatal(e)
							}
						}
						lr59Black = out[len(out)/2]
					}
				})
			}
			meter.ReaderAt = prior
		}
	}
}
