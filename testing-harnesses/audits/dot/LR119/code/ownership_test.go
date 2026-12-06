package main

import (
	"crypto/md5"
	"crypto/sha256"
	"fmt"
	"testing"
)

func TestLR119OwnershipAtAbortBoundaries(t *testing.T) {
	for _, stage := range []string{"partial-read", "sink-failure", "queued-sibling"} {
		t.Run(stage, func(t *testing.T) {
			p := lr119NewPipe(sha256.New(), md5.New(), false, 2, 6)
			var outstanding []*lr119Batch
			count := 1
			if stage == "queued-sibling" {
				count = 2
			}
			for range count {
				b := <-p.free
				outstanding = append(outstanding, b)
				if stage != "partial-read" {
					b.end = 8192
					b.cuts = []int{b.end}
					b.sums = make([][32]byte, 1)
					b.refs.Store(p.consume)
					p.objCh <- b
					p.md5Ch <- b
					p.sumCh <- b
				}
			}
			if stage != "partial-read" {
				for _, b := range outstanding {
					<-b.ready
				}
				p.finish()
			}
			available := len(p.free)
			if available != 6-count {
				t.Fatal("wrong pool state", available, count)
			}
			p.close()
			fmt.Printf("LR119POOL %s requested=%d available-to-return=%d stranded=%d bytes=%d\n", stage, 6, available, count, count*pipeBufBytes)
		})
	}
}
