package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

type windows158 struct {
	d []byte
	q chan *[]byte
}

func (w *windows158) decode(x shape158, dst []byte) error {
	var p *[]byte
	select {
	case p = <-w.q:
	default:
		b := make([]byte, len(w.d), len(w.d)+1<<nativeBlockLog)
		copy(b, w.d)
		p = &b
	}
	win := (*p)[:len(w.d)+len(dst)]
	m := x.model
	e := lzrcDecode(win, len(w.d), x.stream, &m)
	if e == nil {
		copy(dst, win[len(w.d):])
	}
	select {
	case w.q <- p:
	default:
	}
	return e
}
func TestMA158WindowTiming(t *testing.T) {
	var shapes []shape158
	for _, x := range shapes158(t) {
		if x.name == "log128/log4" || x.name == "log128/text64" || x.name == "elf64/elf64" || x.name == "db64/sql64" || x.name == "repeat/repeat64" || x.name == "none/text64" {
			shapes = append(shapes, x)
		}
	}
	for _, x := range shapes {
		m := x.model
		d := packDictValue{data: x.dict, model: &m, wins: newDictWins(x.dict)}
		block := packBlocks{coder: packCoderLZRC, lens: []uint32{uint32(len(x.stream))}, sums: [][32]byte{sha256.Sum256(x.input)}}
		dst := make([]byte, len(x.input))
		modes := []string{"stock", "virtual", "chan1", "chan4", "fresh"}
		for rep := range 5 {
			for j := range modes {
				mode := modes[(j+rep)%len(modes)]
				bound := map[string]int{"chan1": 1, "chan4": 4}[mode]
				w := &windows158{d: x.dict, q: make(chan *[]byte, bound)}
				var a, b runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&a)
				start := time.Now()
				loops := 64
				if strings.HasSuffix(x.name, "/log4") {
					loops = 256
				}
				for i := 0; i < loops; i++ {
					var e error
					switch mode {
					case "stock":
						e = block.decodeBlock(0, x.stream, d, dst, true, nil)
					case "virtual":
						m := x.model
						e = lzrcVirtual158(dst, x.dict, x.stream, &m)
						if e == nil && sha256.Sum256(dst) != block.sums[0] {
							t.Fatal("virtual checksum mismatch")
						}
					case "chan1", "chan4", "fresh":
						e = w.decode(x, dst)
						if e == nil && sha256.Sum256(dst) != block.sums[0] {
							t.Fatal("pool checksum mismatch")
						}
					}
					if e != nil {
						t.Fatal(e)
					}
				}
				elapsed := time.Since(start).Nanoseconds()
				runtime.ReadMemStats(&b)
				if !bytes.Equal(dst, x.input) {
					t.Fatal("wrong decoded block")
				}
				fmt.Printf("MA158CPU %s %d %s %d %d %d\n", x.name, rep, mode, loops, elapsed, b.TotalAlloc-a.TotalAlloc)
			}
		}
	}
}
func TestMA158WindowBurst(t *testing.T) {
	things := shapes158(t)
	for _, x := range things {
		if x.name != "log128/log4" && x.name != "elf64/elf64" {
			continue
		}
		const goros = 16
		for rep := range 5 {
			modes := []string{"stock", "virtual", "chan1", "chan4"}
			for j := range modes {
				mode := modes[(j+rep)%len(modes)]
				pools := make([]*windows158, 8)
				real := make([]packDictValue, len(pools))
				for i := range pools {
					w := &windows158{d: x.dict, q: make(chan *[]byte, map[string]int{"chan1": 1, "chan4": 4}[mode])}
					pools[i] = w
					real[i] = packDictValue{data: x.dict, model: &x.model, wins: newDictWins(x.dict)}
				}
				block := packBlocks{coder: packCoderLZRC, lens: []uint32{uint32(len(x.stream))}, sums: [][32]byte{sha256.Sum256(x.input)}}
				var a, b runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&a)
				ready := make(chan struct{})
				errs := make(chan error, goros)
				var wg sync.WaitGroup
				for id := range goros {
					wg.Go(func() {
						local := make([]byte, len(x.input))
						<-ready
						for range 16 {
							var e error
							switch mode {
							case "stock":
								e = block.decodeBlock(0, x.stream, real[id%len(real)], local, true, nil)
							case "virtual":
								m := x.model
								e = lzrcVirtual158(local, x.dict, x.stream, &m)
								if e == nil && sha256.Sum256(local) != block.sums[0] {
									e = fmt.Errorf("virtual changed bytes")
								}
							case "chan1", "chan4":
								e = pools[id%len(pools)].decode(x, local)
								if e == nil && sha256.Sum256(local) != block.sums[0] {
									e = fmt.Errorf("bounded pool changed bytes")
								}
							}
							if e != nil {
								errs <- e
								return
							}
						}
					})
				}
				now := time.Now()
				close(ready)
				wg.Wait()
				ns := time.Since(now).Nanoseconds()
				runtime.ReadMemStats(&b)
				close(errs)
				for e := range errs {
					t.Fatal(e)
				}
				idle := 0
				for _, p := range pools {
					idle += len(p.q) * (len(x.dict) + 1<<nativeBlockLog)
				}
				fmt.Printf("MA158BURST %s %d %s %d %d %d\n", x.name, rep, mode, ns, b.TotalAlloc-a.TotalAlloc, idle)
			}
		}
	}
}
