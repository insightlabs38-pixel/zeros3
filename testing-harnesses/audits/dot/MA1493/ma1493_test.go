package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"sort"
	"testing"
)

type ma1493Sample struct {
	buffer            []byte
	fences            []uint64
	starts            []int
	step, headStep, n int
}

func ma1493HeadOf(buf []byte, i int) []byte {
	at := remoteReadIndexHeader + i*remoteReadIndexEntry
	return buf[at : at+remoteReadIndexEntry]
}
func ma1493Build(buf []byte, index *ma1490Index, payloadStep, headStep int) *ma1493Sample {
	// A previously validated wire buffer remains immutable. The projection for
	// this lookup experiment is built from validated starts, then owns neither
	// the reference decoded row array nor the dense offsets.
	n := len(index.starts)
	x := &ma1493Sample{buffer: buf, step: payloadStep, headStep: headStep, n: n}
	for i := 0; i < n; i += payloadStep {
		x.starts = append(x.starts, index.starts[i])
	}
	for i := 0; i < n; i += headStep {
		x.fences = append(x.fences, binary.LittleEndian.Uint64(ma1493HeadOf(buf, min(i+headStep, n)-1)))
	}
	return x
}
func (x *ma1493Sample) find(off uint64) (remoteReadEntry, bool) {
	group := sort.Search(len(x.fences), func(i int) bool { return x.fences[i] >= off })
	if group == len(x.fences) {
		return remoteReadEntry{}, false
	}
	base := group * x.headStep
	m := sort.Search(min(x.n-base, x.headStep), func(i int) bool {
		return binary.LittleEndian.Uint64(ma1493HeadOf(x.buffer, base+i)) >= off
	})
	i := base + m
	if i == x.n {
		return remoteReadEntry{}, false
	}
	e := ma1493HeadOf(x.buffer, i)
	if binary.LittleEndian.Uint64(e) != off {
		return remoteReadEntry{}, false
	}
	row := i / x.step
	from := row * x.step
	pos := x.starts[row]
	for j := from; j < i; j++ {
		pos += int(binary.LittleEndian.Uint32(ma1493HeadOf(x.buffer, j)[12:]))
	}
	end := pos + int(binary.LittleEndian.Uint32(e[12:]))
	return remoteReadEntry{off: off, kind: e[8], data: x.buffer[pos:end:end]}, true
}

func ma1493Input(n int, seed uint64) ([]byte, []uint64) {
	buf := ma1490Wire(n, "mixed")
	keys := make([]uint64, n)
	rng := rand.New(rand.NewPCG(seed, 1493))
	var off uint64
	for i := range keys {
		off += uint64(90 + rng.IntN(128000))
		if i%19 == 0 {
			off += 400000
		}
		keys[i] = off
		binary.LittleEndian.PutUint64(ma1493HeadOf(buf, i), off)
	}
	return buf, keys
}

func TestMA1493SampledRemoteIndex(t *testing.T) {
	for _, n := range []int{512, 8192, 65536} {
		wire, keys := ma1493Input(n, 37)
		dense, e := ma1490Parse(wire, false)
		mustOK(t, e)
		for _, cfg := range [][2]int{{1, 64}, {8, 64}, {16, 64}, {64, 64}, {16, 256}} {
			x := ma1493Build(wire, dense, cfg[0], cfg[1])
			for i, k := range keys {
				for _, q := range []uint64{k, k + 1} {
					a, ok := dense.find(q)
					z, hit := x.find(q)
					if hit != ok || a.kind != z.kind || a.off != z.off || !bytes.Equal(a.data, z.data) {
						t.Fatal("sample lookup differs", n, cfg, i)
					}
				}
			}
			t.Logf("MA1493 verified n=%d payload_stride=%d key_stride=%d lookups=%d starts=%d fences=%d", n, cfg[0], cfg[1], 2*n, len(x.starts), len(x.fences))
		}
	}
}

func BenchmarkMA1493SampledRemoteIndex(b *testing.B) {
	for _, n := range []int{512, 8192, 65536} {
		wire, keys := ma1493Input(n, 73)
		orig, e := parseRemoteReadIndex(wire)
		if e != nil {
			b.Fatal(e)
		}
		dense, e := ma1490Parse(wire, false)
		if e != nil {
			b.Fatal(e)
		}
		cfg := []struct {
			name string
			fn   func(uint64) (remoteReadEntry, bool)
		}{{"stock", orig.find}, {"offset", dense.find}}
		for _, c := range [][2]int{{1, 64}, {8, 64}, {16, 64}, {64, 64}, {16, 256}} {
			s := ma1493Build(wire, dense, c[0], c[1])
			cfg = append(cfg, struct {
				name string
				fn   func(uint64) (remoteReadEntry, bool)
			}{fmt.Sprintf("p%df%d", c[0], c[1]), s.find})
		}
		for _, shape := range []string{"uniform", "local128"} {
			const N = 16384
			tape := make([]uint64, N)
			rng := rand.New(rand.NewPCG(733, 1493))
			for i := range tape {
				at := rng.IntN(n)
				if shape == "local128" {
					at = ((i / 64 * 391) + rng.IntN(min(128, n))) % n
				}
				tape[i] = keys[at]
				if i%5 == 0 {
					tape[i]++
				}
			}
			for _, c := range cfg {
				b.Run(fmt.Sprintf("n%d/%s/%s", n, shape, c.name), func(b *testing.B) {
					b.ReportAllocs()
					i, sum := 0, 0
					for b.Loop() {
						if r, ok := c.fn(tape[i&(N-1)]); ok {
							sum += len(r.data)
						}
						i++
					}
					ma1490Sink = sum
				})
			}
		}
	}
}
