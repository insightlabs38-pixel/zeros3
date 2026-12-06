package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/rand"
	"runtime"
	"slices"
	"strings"
	"testing"
)

type lr90Input struct {
	wire []byte
	offs []uint64
	ends []int
}

func wire90(n int, mode string, seed int64) lr90Input {
	r := rand.New(rand.NewSource(seed))
	first := remoteReadIndexHeader + n*remoteReadIndexEntry
	c := lr90Input{make([]byte, first), make([]uint64, n), make([]int, n+1)}
	copy(c.wire, "ZSRI")
	c.wire[4], c.wire[5] = 1, 14
	binary.LittleEndian.PutUint32(c.wire[8:], uint32(n))
	binary.LittleEndian.PutUint32(c.wire[12:], 113)
	c.ends[0] = first
	off := uint64(40)
	for i := range n {
		off += uint64(19 + r.Intn(1<<17))
		c.offs[i] = off
		row := c.wire[remoteReadIndexHeader+i*remoteReadIndexEntry:]
		binary.LittleEndian.PutUint64(row, off)
		kind := i % 3
		var count int
		switch mode {
		case "short":
			count = 32 * (1 + r.Intn(2))
		case "mixed":
			count = [...]int{32 * (1 + r.Intn(8)), 36 + 36*(1+r.Intn(32)), r.Intn(512)}[kind]
			if i%997 == 0 {
				count = 16000
			}
		case "sparse":
			count = [...]int{0, 32, 256}[kind]
		default:
			panic(mode)
		}
		row[8] = byte(kind)
		binary.LittleEndian.PutUint32(row[12:], uint32(count))
		c.wire = append(c.wire, make([]byte, count)...)
		c.ends[i+1] = len(c.wire)
		for j := c.ends[i]; j < c.ends[i+1]; j++ {
			c.wire[j] = byte(i*41 + j*13)
		}
	}
	c.wire = slices.Clone(c.wire)
	return c
}

func TestLR90ProjectionParity(t *testing.T) {
	for _, n := range []int{1, 7, 8, 9, 31, 32, 33, 513, 8193} {
		for _, mode := range []string{"short", "mixed", "sparse"} {
			c := wire90(n, mode, int64(n)*57)
			ri, err := parseRemoteReadIndex(c.wire)
			if err != nil || ri.rawLog != 14 || ri.align != 113 || ri.bytes != int64(len(c.wire)) {
				t.Fatal(n, mode, err)
			}
			for i, off := range c.offs {
				e, ok := ri.find(off)
				want := c.wire[c.ends[i]:c.ends[i+1]]
				if !ok || e.off != off || e.kind != uint8(i%3) || !bytes.Equal(e.data, want) || len(e.data) != cap(e.data) {
					t.Fatal(n, mode, i, "wrong entry")
				}
				if len(want) != 0 && &want[0] != &e.data[0] {
					t.Fatal("copied data")
				}
				if _, found := ri.find(off + 1); found {
					t.Fatal("false positive", i)
				}
			}
			for _, off := range []uint64{0, ^uint64(0)} {
				if _, found := ri.find(off); found {
					t.Fatal("out of range hit", off)
				}
			}
		}
	}
	// Consistent classifications for truncated header/directory/payload and
	// independently invalid header and metadata fields.
	c := wire90(33, "mixed", 843)
	tests := []struct {
		at, val int
		want    string
	}{
		{0, 0, "bad header"}, {4, 2, "bad header"}, {6, 1, "bad raw block size"},
		{15, 255, "bad raw block size"}, {11, 255, "bad entry count"},
		{remoteReadIndexHeader + 8, 3, "bad entry 0"}, {remoteReadIndexHeader + 9, 1, "bad entry 0"},
		{remoteReadIndexHeader + 15, 255, "bad entry 0"},
	}
	for _, x := range tests {
		wire := slices.Clone(c.wire)
		wire[x.at] = byte(x.val)
		if _, err := parseRemoteReadIndex(wire); err == nil || !strings.HasSuffix(err.Error(), x.want) {
			t.Fatal(x, err)
		}
	}
	for _, l := range []int{0, 8, 16, 512, len(c.wire) - 1} {
		if _, err := parseRemoteReadIndex(c.wire[:l]); err == nil {
			t.Fatal("truncated index accepted", l)
		}
	}
	if _, err := parseRemoteReadIndex(append(c.wire, 0)); err == nil ||
		!strings.HasSuffix(err.Error(), "entries do not tile the index") {
		t.Fatal("tail mismatch", err)
	}
}

var sink90 *remoteReadIndex
var sinkLen90 int

func BenchmarkLR90(b *testing.B) {
	for _, n := range []int{16, 512, 8192, 65536} {
		for _, mode := range []string{"short", "mixed"} {
			c := wire90(n, mode, int64(n)*177)
			ri, err := parseRemoteReadIndex(c.wire)
			if err != nil {
				b.Fatal(err)
			}
			prefix := fmt.Sprintf("%d/%s", n, mode)
			b.Run(prefix+"/parse", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					sink90, err = parseRemoteReadIndex(c.wire)
					if err != nil {
						b.Fatal(err)
					}
				}
			})
			for _, order := range []string{"uniform", "zipf", "miss"} {
				r := rand.New(rand.NewSource(3984629))
				z := rand.NewZipf(r, 1.10, 1, uint64(n-1))
				trace := make([]uint64, 8192)
				for i := range trace {
					if order == "zipf" {
						trace[i] = c.offs[z.Uint64()]
					} else {
						trace[i] = c.offs[r.Intn(n)]
						if order == "miss" {
							trace[i]++
						}
					}
				}
				b.Run(prefix+"/"+order, func(b *testing.B) {
					b.ReportAllocs()
					var q, sum int
					for b.Loop() {
						e, _ := ri.find(trace[q&8191])
						sum += len(e.data)
						q++
					}
					sinkLen90 = sum
				})
			}
		}
	}
	sink90 = nil
}

func TestLR90Resident(t *testing.T) {
	for _, n := range []int{512, 8192} {
		c := wire90(n, "mixed", 47329)
		for rep := range 5 {
			var a, b runtime.MemStats
			h := make([]*remoteReadIndex, 24)
			runtime.GC()
			runtime.ReadMemStats(&a)
			for i := range h {
				var err error
				h[i], err = parseRemoteReadIndex(c.wire)
				if err != nil {
					t.Fatal(err)
				}
			}
			runtime.GC()
			runtime.ReadMemStats(&b)
			fmt.Printf("LR90HEAP\t%d\t%d\t%d\t%d\t%d\n", n, rep, len(h), len(c.wire), int64(b.HeapAlloc)-int64(a.HeapAlloc))
			runtime.KeepAlive(h)
		}
	}
}
