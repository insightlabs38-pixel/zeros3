package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand"
	"time"
)

const words = 624
const stateBytes = 4 * words

type state [words]uint32

func twist(m *state) {
	const upper, lower = 0x80000000, 0x7fffffff
	mix := func(a, b uint32) uint32 { y := a&upper | b&lower; return y>>1 ^ -(y&1)&0x9908b0df }
	for i := range 227 {
		m[i] = m[i+397] ^ mix(m[i], m[i+1])
	}
	for i := 227; i < 623; i++ {
		m[i] = m[i-227] ^ mix(m[i], m[i+1])
	}
	m[623] = m[396] ^ mix(m[623], m[0])
}
func emit(m state, at int, p []byte) {
	for len(p) > 0 {
		if at == words {
			twist(&m)
			at = 0
		}
		n := min(words-at, len(p)/4)
		for j, y := range m[at : at+n] {
			y ^= y >> 11
			y ^= y << 7 & 0x9d2c5680
			y ^= y << 15 & 0xefc60000
			binary.LittleEndian.PutUint32(p[4*j:], y^y>>18)
		}
		p, at = p[4*n:], at+n
	}
}
func seek(initial state, ck []state, stride, off int, p []byte) int {
	at := off / 4
	block := at / words
	at %= words
	i := block / stride
	m := initial
	if i > 0 {
		m = ck[i-1]
	}
	for range block - i*stride {
		twist(&m)
	}
	emit(m, at, p)
	return i
}
func main() {
	const size = 64 << 20
	var initial state
	initial[0] = 5489
	for i := 1; i < words; i++ {
		v := initial[i-1]
		initial[i] = 1812433253*(v^(v>>30)) + uint32(i)
	}
	twist(&initial)
	full := make([]byte, size)
	emit(initial, 0, full)
	if binary.LittleEndian.Uint32(full[:4]) != 3499211612 {
		panic("standard seeded simulation reference mismatch")
	}
	fmt.Printf("body=%x bytes=%d\n", sha256.Sum256(full), len(full))
	rng := rand.New(rand.NewSource(992))
	for _, rangeSize := range []int{4096, 65536} {
		offsets := make([]int, 512)
		for i := range offsets {
			offsets[i] = 4 * rng.Intn((size-rangeSize)/4)
		}
		// All arms replay exact same offset sequence. Alternate order with repeat.
		for repeat := 0; repeat < 2; repeat++ {
			strides := []int{52, 105, 210, 420, 840}
			if repeat == 1 {
				strides = []int{840, 420, 210, 105, 52}
			}
			for _, stride := range strides {
				m := initial
				n := (size/4 - 1) / words / stride
				ck := make([]state, n)
				for i := range ck {
					for range stride {
						twist(&m)
					}
					ck[i] = m
				}
				p := make([]byte, rangeSize)
				dst := sha256.New()
				indexes := make([]int, len(offsets))
				begin := time.Now()
				for i, off := range offsets {
					indexes[i] = seek(initial, ck, stride, off, p)
					dst.Write(p)
					if !bytes.Equal(p, full[off:off+rangeSize]) {
						panic("exact range")
					}
				}
				wall := time.Since(begin)
				for _, group := range []int{1, 4, 16} {
					var bytesTouched, physical int64
					for k := 0; k < n; k += group {
						l := min(group, n-k) * stateBytes
						physical += int64((l + 4095) / 4096 * 4096)
					}
					for _, i := range indexes {
						if i == 0 {
							continue
						}
						part := (i - 1) / group
						bytesTouched += int64(min(group, n-part*group) * stateBytes)
					}
					fmt.Printf("range=%d repeat=%d stride=%d group=%d states=%d stored_raw=%d rounded_part=%d read_component_bytes=%d cpu_proxy_wall_ns=%d range_digest=%x\n", rangeSize, repeat, stride, group, n, n*stateBytes, physical, bytesTouched, wall.Nanoseconds(), dst.Sum(nil))
				}
			}
		}
	}
}
