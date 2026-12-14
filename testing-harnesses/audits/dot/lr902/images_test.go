package cdc

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestLR902ImagesExact(t *testing.T) {
	for _, name := range []string{"amd64", "i386", "arm64"} {
		data, e := os.ReadFile(filepath.Join(os.Getenv("LR902_IMG"), name+".img"))
		if e != nil {
			t.Fatal(e)
		}
		want, n := stream(data, cdcMaxChunkSize, cdcCut)
		for _, width := range []int{37, 4096, 32768, cdcMaxChunkSize} {
			for i, scan := range []scanner{prefixGate, eachKiB, phaseAny, phaseDense} {
				got, num := stream(data, width, with(scan))
				if got != want || num != n {
					t.Fatalf("%s width=%d arm=%d got %x/%d want %x/%d", name, width, i, got, num, want, n)
				}
			}
		}
		t.Logf("LR902 exact image=%s bytes=%d cuts=%d digest=%x", name, len(data), n, want)
	}
}
func BenchmarkLR902WholeImage(b *testing.B) {
	for _, name := range []string{"amd64", "i386", "arm64"} {
		data, e := os.ReadFile(filepath.Join(os.Getenv("LR902_IMG"), name+".img"))
		if e != nil {
			b.Fatal(e)
		}
		for _, width := range []int{4096, cdcMaxChunkSize} {
			for arm, cut := range []cutter{cdcCut, with(prefixGate), with(eachKiB), with(phaseAny), with(phaseDense), cdcCut} {
				b.Run(fmt.Sprintf("%s/width=%d/arm=%d", name, width, arm), func(b *testing.B) {
					b.SetBytes(int64(len(data)))
					b.ReportAllocs()
					for i := 0; i < b.N; i++ {
						_, sink = stream(data, width, cut)
					}
				})
			}
		}
	}
}
