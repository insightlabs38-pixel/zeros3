package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestMA318PriceEdges(t *testing.T) {
	read := func(path string) []byte {
		b, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		return b[:min(len(b), 64<<10)]
	}
	r := rand.New(rand.NewSource(315))
	random := make([]byte, 64<<10)
	_, _ = r.Read(random)
	source := read(filepath.Join(runtime.GOROOT(), "src", "runtime", "proc.go"))
	mixed := bytes.Clone(random)
	for i := 0; i < len(mixed); i += 421 {
		copy(mixed[i:], source[i:i+min(120, len(mixed)-i)])
	}
	files := [][]byte{random, source, bytes.Repeat([]byte("text body repeated in archive value\n"), 1700), read("testdata/p7/pa_lz4_raw.parquet"), read("testdata/p7/rocksdb_lz4_small.sst"), mixed, read(filepath.Join(runtime.GOROOT(), "bin", "go")), read(filepath.Join(runtime.GOROOT(), "bin", "gofmt")), read(filepath.Join(runtime.GOROOT(), "src", "net", "http", "server.go"))}
	for mode, data := range files {
		for primed := 0; primed < 2; primed++ {
			var dict []byte
			if primed == 1 {
				dict = source[:min(len(source), 32<<10)]
			}
			e := newLZRCEncoder()
			e.setDict(dict, nil)
			limit := len(data)*2 + 256
			want, ok := e.ma318EncodeStock(nil, data, limit)
			if !ok {
				t.Fatal(mode, primed)
			}
			fmt.Printf("MA318C %d %d %d %x\n", mode, primed, len(want), sha256.Sum256(want))
			w := make([]byte, len(dict)+len(data))
			copy(w, dict)
			var m lzrcModel
			m.reset()
			if e := lzrcDecode(w, len(dict), want, &m); e != nil || !bytes.Equal(w[len(dict):], data) {
				t.Fatal(mode, primed, e)
			}
			f := []func([]byte, []byte, int) ([]byte, bool){e.ma318EncodeStock, e.encodeBlock, e.ma318EncodeStock, e.ma318EncodeNarrow}
			for _, ceiling := range []int{1, len(want) / 2, len(want), len(want) + 4} {
				for _, g := range f {
					a, sa := e.ma318EncodeStock(nil, data, ceiling)
					b, sb := g(nil, data, ceiling)
					if sa != sb || !bytes.Equal(a, b) {
						t.Fatal(mode, primed, ceiling)
					}
				}
			}
			for round := 0; round < 5; round++ {
				for i := 0; i < 4; i++ {
					arm := (round + i) % 4
					var got []byte
					cpu := ma318CPUtime()
					at := time.Now()
					for j := 0; j < 2; j++ {
						got, ok = f[arm](got[:0], data, limit)
						if !ok {
							t.Fatal(mode)
						}
					}
					ns := time.Since(at).Nanoseconds()
					cpu = ma318CPUtime() - cpu
					if !bytes.Equal(got, want) {
						t.Fatal(mode, primed, round, arm, "encoded bytes differ")
					}
					fmt.Printf("MA318B %d %d %d %d %d %d\n", mode, primed, round, arm, ns, cpu)
				}
			}
		}
	}
}

func TestMA318PriceTablesExact(t *testing.T) {
	e := newLZRCEncoder()
	r := rand.New(rand.NewSource(318))
	for i := 0; i < 1200; i++ {
		for ls := range e.p.slot {
			for k := range e.p.slot[ls] {
				e.p.slot[ls][k] = uint16(1 + r.Intn(2047))
			}
		}
		for k := range e.p.special {
			e.p.special[k] = uint16(1 + r.Intn(2047))
		}
		for k := range e.p.align {
			e.p.align[k] = uint16(1 + r.Intn(2047))
		}
		e.ma318PricesStock()
		slot, dist, align := e.slotPrices, e.distPrices, e.alignPrices
		e.updatePrices()
		if e.slotPrices != slot || e.distPrices != dist || e.alignPrices != align {
			t.Fatal(i)
		}
	}
	arms := []func(*lzrcEncoder){(*lzrcEncoder).ma318PricesStock, (*lzrcEncoder).updatePrices, (*lzrcEncoder).ma318PricesStock, (*lzrcEncoder).ma318PricesNarrow}
	for round := 0; round < 7; round++ {
		for k := 0; k < 4; k++ {
			arm := (k + round) % 4
			at := time.Now()
			for i := 0; i < 4000; i++ {
				arms[arm](e)
			}
			fmt.Printf("MA318P %d %d %d\n", round, arm, time.Since(at).Nanoseconds())
		}
	}
}

func ma318CPUtime() int64 {
	var r syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &r); err != nil {
		panic(err)
	}
	return r.Utime.Nano() + r.Stime.Nano()
}
