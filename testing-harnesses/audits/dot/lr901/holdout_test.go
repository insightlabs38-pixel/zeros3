package cdc

import (
	"crypto/sha256"
	"fmt"
	"os"
	"testing"
)

func lr901Shapes(tb testing.TB) []struct {
	name string
	body []byte
} {
	tb.Helper()
	s := shapes(tb)
	chin, e := os.ReadFile(os.Getenv("LR901_chinook"))
	if e != nil {
		tb.Fatal(e)
	}
	tb.Logf("LR901 public SQLite bytes=%d sha256=%x", len(chin), sha256.Sum256(chin))
	return append(s, struct {
		name string
		body []byte
	}{"chinook", chin})
}

func TestLR901StreamingExact(t *testing.T) {
	for _, x := range lr901Shapes(t) {
		want, n := stream(x.body, cdcMaxChunkSize, cdcCut)
		for _, width := range []int{37, 4096, 32768, cdcMaxChunkSize} {
			for arm, scan := range []scanner{phaseAny, phaseDense} {
				got, count := stream(x.body, width, with(scan))
				if got != want || count != n {
					t.Fatalf("%s/%d/%d boundaries %x/%x", x.name, width, arm, got, want)
				}
			}
		}
		t.Logf("LR901 exact corpus=%s chunks=%d offsets=%x", x.name, n, want)
	}
}

var lr901Sink [32]byte

func BenchmarkLR901(b *testing.B) {
	for _, x := range lr901Shapes(b) {
		for _, width := range []int{4096, cdcMaxChunkSize} {
			for arm, scan := range []cutter{cdcCut, with(prefixGate), with(eachKiB), with(phaseAny), with(phaseDense), cdcCut} {
				b.Run(fmt.Sprintf("%s/width=%d/arm=%d", x.name, width, arm), func(b *testing.B) {
					b.SetBytes(int64(len(x.body)))
					b.ReportAllocs()
					for i := 0; i < b.N; i++ {
						lr901Sink, _ = stream(x.body, width, scan)
					}
				})
			}
		}
	}
}
