package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type ma1480Block struct {
	dict              *packDict
	original, encoded []byte
	sum               [32]byte
}

func TestMA1480CrossDictionaryWindows(t *testing.T) {
	for _, scope := range []struct{ n, width int }{{8, 16 << 10}, {24, 128 << 10}, {8, 240 << 10}} {
		set := make([]ma1480Block, scope.n)
		for i := range set {
			data := df72Text(19001+i*37, scope.width)
			dict := newNativeDict(data, nil)
			if dict == nil {
				t.Fatal("corpus did not make a verified native dictionary", i)
			}
			tail := data[max(0, len(data)-(24<<10)):]
			body := make([]byte, 0, 104<<10)
			for len(body) < 104<<10 {
				body = append(body, tail...)
			}
			body = body[:104<<10]
			comp := newBlockCompressor(true, 16)
			comp.blk, comp.native = dict, true
			out, ok := comp.encodeNative(body)
			if !ok {
				t.Fatal("corpus did not make a verified native record", i)
			}
			set[i] = ma1480Block{dict, body, bytes.Clone(out), sha256.Sum256(body)}
		}
		for _, shape := range []string{"alternating", "skewed", "burst"} {
			order := make([]int, scope.n*16)
			rng := rand.New(rand.NewSource(1480))
			for i := range order {
				order[i] = i % scope.n
				if shape == "burst" {
					order[i] = (i / 8) % scope.n
				}
				if shape == "skewed" && rng.Intn(5) != 0 {
					order[i] = rng.Intn(3)
				}
			}
			for p := 0; p < 3; p++ {
				for j := 0; j < 3; j++ {
					arm := []int{0, 1, 4}[(p+j)%3]
					ma1480Spill = make(chan *[]byte, 8)
					ma1480Tagged.entries = nil
					runtime.GC()
					runtime.GC()
					var pre, post, retained runtime.MemStats
					var created, requested, hits, copies atomic.Int64
					runtime.ReadMemStats(&pre)
					contexts := make([]packDictValue, len(set))
					for i, s := range set {
						row := packDictValue{data: s.dict.data, model: s.dict.model}
						if arm == 0 {
							w := newDictWins(s.dict.data)
							row.wins = w
							orig := w.New
							w.New = func() any {
								x := orig()
								created.Add(1)
								requested.Add(int64(cap(*x.(*[]byte))))
								return x
							}
						} else if arm >= 2 && arm != 4 {
							row.wins = &ma1480Window{
								prefix: s.dict.data, own: make(chan *[]byte, arm-1), alloc: &created, bytes: &requested,
							}
						} else if arm == 4 {
							row.wins = &ma1480TagPool{id: uint64(i + 1), prefix: s.dict.data, alloc: &created, bytes: &requested, hits: &hits, copies: &copies}
						}
						contexts[i] = row
					}
					start := time.Now()
					var wrong atomic.Bool
					var ready, done sync.WaitGroup
					const readers = 4
					ready.Add(readers)
					done.Add(readers)
					goRead := make(chan struct{})
					for worker := range readers {
						go func() {
							defer done.Done()
							ready.Done()
							<-goRead
							for j := worker; j < len(order); j += readers {
								i := order[j]
								s, c := set[i], contexts[i]
								b, e := decodePackPayloadD(packCodecNative, s.encoded, uint32(len(s.original)), s.sum, nil,
									func(h [32]byte) (packDictValue, error) {
										if h != s.dict.sha {
											return packDictValue{}, fmt.Errorf("unexpected requested dictionary")
										}
										return c, nil
									}, true)
								if e != nil || !bytes.Equal(b, s.original) {
									wrong.Store(true)
								}
							}
						}()
					}
					ready.Wait()
					close(goRead)
					done.Wait()
					elapsed := time.Since(start)
					runtime.ReadMemStats(&post)
					if wrong.Load() {
						t.Fatal("native block or digest differs", arm)
					}
					runtime.GC()
					runtime.ReadMemStats(&retained)
					runtime.KeepAlive(contexts)
					t.Logf("MA1480 mixed shape=%s dicts=%d width=%d pair=%d arm=%d ns=%d alloc=%d retained=%d leased_windows=%d window_bytes=%d tagged_hits=%d prefix_copies=%d",
						shape, scope.n, scope.width, p, arm, elapsed.Nanoseconds(), post.TotalAlloc-pre.TotalAlloc, int64(retained.HeapAlloc)-int64(pre.HeapAlloc), created.Load(), requested.Load(), hits.Load(), copies.Load())
				}
			}
		}
	}
}
