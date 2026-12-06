package main

import (
	"fmt"
	"runtime"
	"sync"
	"testing"
)

func TestMA158WindowResidency(t *testing.T) {
	var dict []byte
	for _, x := range shapes158(t) {
		if x.name == "log128/log4" {
			dict = x.dict
			break
		}
	}
	const contexts = 48
	for _, active := range []int{1, 4, 12} {
		for _, mode := range []string{"stock", "chan1", "chan4", "virtual"} {
			for rep := range 4 {
				// Control attempt: measure idle windows, not the bytes necessary to
				// serve these active readers. A forced burst holds all simultaneously.
				runtime.GC()
				runtime.GC()
				var a, b, c, d runtime.MemStats
				runtime.ReadMemStats(&a)
				stock := make([]*sync.Pool, contexts)
				bounded := make([]chan *[]byte, contexts)
				for k := range contexts {
					switch mode {
					case "stock":
						stock[k] = newDictWins(dict)
					case "chan1":
						bounded[k] = make(chan *[]byte, 1)
					case "chan4":
						bounded[k] = make(chan *[]byte, 4)
					}
					var borrowed []*[]byte
					for range active {
						var w *[]byte
						switch mode {
						case "stock":
							w = stock[k].Get().(*[]byte)
						case "chan1", "chan4":
							z := make([]byte, len(dict), len(dict)+1<<nativeBlockLog)
							copy(z, dict)
							w = &z
						case "virtual":
							continue
						}
						borrowed = append(borrowed, w)
					}
					for _, w := range borrowed {
						if mode == "stock" {
							stock[k].Put(w)
						} else {
							select {
							case bounded[k] <- w:
							default:
							}
						}
					}
				}
				runtime.ReadMemStats(&b)
				runtime.GC()
				runtime.ReadMemStats(&c)
				runtime.GC()
				runtime.ReadMemStats(&d)
				runtime.KeepAlive(stock)
				runtime.KeepAlive(bounded)
				fmt.Printf("MA158RSS %s %d %d %d %d %d %d\n", mode, active, rep, b.TotalAlloc-a.TotalAlloc, int64(b.HeapAlloc)-int64(a.HeapAlloc), int64(c.HeapAlloc)-int64(a.HeapAlloc), int64(d.HeapAlloc)-int64(a.HeapAlloc))
			}
		}
	}
}
