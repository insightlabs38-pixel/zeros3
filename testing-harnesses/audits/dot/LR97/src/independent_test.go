package main

import (
	"fmt"
	"io"
	"strings"
	"sync"
	"testing"
)

func TestLR97IndependentFailure(t *testing.T) {
	a, _, af, an := genFixture159(t, 3000, 18, 7)
	b, _, bf, bn := genFixture159(t, 2300, 11, 6)
	type run struct {
		g     *nsGen
		r     io.ReaderAt
		known int64
		bad   bool
	}
	first := run{a, af, an, false}
	second := run{b, bf, bn, false}
	failed := run{a, tail159{af, an, 2}, an, true}
	inputs := []run{first, second, failed, first, second, first, second, first, second}
	for _, mode := range []int{0, 1, 2} {
		var wg sync.WaitGroup
		ready := make(chan struct{})
		bound := make(chan struct{}, 1)
		outcome := make(chan error, len(inputs))
		for i, x := range inputs {
			wg.Go(func() {
				<-ready
				var e error
				switch mode {
				case 0:
					e = scanParallel159(x.g, x.r, x.known, 64<<10, true)
				case 1:
					e = pipeline197(x.g, x.r, x.known, 64<<10, 2, 2, true)
				case 2:
					select {
					case bound <- struct{}{}:
						e = pipeline197(x.g, x.r, x.known, 64<<10, 2, 2, true)
						<-bound
					default:
						e = scanGeneration159(x.g, x.r, x.known, 64<<10, true)
					}
				}
				if x.bad && (e == nil || !strings.Contains(e.Error(), "checksum mismatch")) || !x.bad && e != nil {
					outcome <- fmt.Errorf("mode %d input %d bad=%t: %v", mode, i, x.bad, e)
				} else {
					outcome <- nil
				}
			})
		}
		close(ready)
		wg.Wait()
		close(outcome)
		for v := range outcome {
			if v != nil {
				t.Fatal(v)
			}
		}
	}
}
