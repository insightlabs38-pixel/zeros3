package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"testing"
	"time"
)

var lr120Stop = errors.New("isolated upload interrupted")

type lr120StopReader struct{}

func (lr120StopReader) Read([]byte) (int, error) { return 0, lr120Stop }
func TestLR120ContendingBufferLeases(t *testing.T) {
	const n = 6
	rounds := 4
	copies := 800000
	if os.Getenv("LR120_SHORT") == "1" {
		rounds = 1
		copies = 100000
	}
	data := bytes.Repeat([]byte("Capped ordinary pipeline jobs, same logical bytes."), copies)
	sha, md := sha256.Sum256(data), md5.Sum(data)
	for _, scenario := range []string{"steady", "fragmented", "interrupt"} {
		for rep := range rounds {
			for step := range 2 {
				mode := (rep + step) % 2
				initial := 6
				if mode == 1 {
					initial = 0
				}
				var meter lr120Meter
				var wg sync.WaitGroup
				signal := make(chan struct{})
				fatal := make([]error, n)
				for i := range n {
					wg.Go(func() {
						<-signal
						var r io.Reader = bytes.NewReader(data)
						fail := scenario == "interrupt" && i%2 == 0
						if fail {
							r = io.MultiReader(bytes.NewReader(data[:2<<20]), lr120StopReader{})
						}
						if scenario == "fragmented" {
							r = lr120ReadLimit{r}
						}
						var leases int
						sink := &lr120Sink{}
						got, e := (&Store{}).lr120Ingest(r, true, ingestOptions{size: int64(len(data))}, sink, initial, &leases, &meter)
						if fail {
							if !errors.Is(e, lr120Stop) || sink.done {
								fatal[i] = fmt.Errorf("wrong interruption: %v", e)
							}
						} else if e != nil || got.objSHA256 != sha || got.etagMD5 != md || sink.bytes != len(data) || !sink.done {
							fatal[i] = fmt.Errorf("wrong completed output: %v", e)
						}
					})
				}
				at := time.Now()
				close(signal)
				wg.Wait()
				for _, e := range fatal {
					if e != nil {
						t.Fatal(e)
					}
				}
				if meter.live.Load() != 0 || meter.peak.Load() > n*pipeBuffers {
					t.Fatal("lease bound violated", meter.live.Load(), meter.peak.Load())
				}
				fmt.Printf("LR120CROWD %s %d %d %d %d %d\n", scenario, rep, mode, meter.peak.Load(), int(meter.peak.Load())*pipeBufBytes, time.Since(at).Nanoseconds())
			}
		}
	}
}
