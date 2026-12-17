package ma5042

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"slices"
	"testing"
)

type kind uint8

const (
	heap kind = iota
	stack8
	stack16
	twoPass
)

func visitReady(keys [][2]string, ledger map[[2]string]*retireEnt, consume func([2]string, *retireEnt)) {
	for k, e := range ledger {
		if e.swapped {
			keys = append(keys, k)
		}
	}
	slices.SortFunc(keys, compareRetirePathKeys)
	for _, k := range keys {
		consume(k, ledger[k])
	}
}

// Separate lifetimes so the heap control does not reserve either candidate
// buffer on its stack when the compiler chooses a shared frame.
//
//go:noinline
func visitHeap(ledger map[[2]string]*retireEnt, consume func([2]string, *retireEnt)) {
	visitReady(nil, ledger, consume)
}

//go:noinline
func visitStack8(ledger map[[2]string]*retireEnt, consume func([2]string, *retireEnt)) {
	var scratch [8][2]string
	visitReady(scratch[:0], ledger, consume)
}

//go:noinline
func visitStack16(ledger map[[2]string]*retireEnt, consume func([2]string, *retireEnt)) {
	var scratch [16][2]string
	visitReady(scratch[:0], ledger, consume)
}

//go:noinline
func visitTwoPass(ledger map[[2]string]*retireEnt, consume func([2]string, *retireEnt)) {
	n := 0
	for _, e := range ledger {
		if e.swapped {
			n++
		}
	}
	if n != 0 {
		visitReady(make([][2]string, 0, n), ledger, consume)
	}
}

func visit(mode kind, ledger map[[2]string]*retireEnt, consume func([2]string, *retireEnt)) {
	switch mode {
	case heap:
		visitHeap(ledger, consume)
	case stack8:
		visitStack8(ledger, consume)
	case stack16:
		visitStack16(ledger, consume)
	case twoPass:
		visitTwoPass(ledger, consume)
	}
}

func layout(n, ready int) map[[2]string]*retireEnt {
	m := make(map[[2]string]*retireEnt, n)
	var buf [12]byte
	binary.LittleEndian.PutUint32(buf[8:], 0x41535452)
	for i := range n {
		binary.LittleEndian.PutUint64(buf[:], uint64(i))
		d := sha256.Sum256(buf[:])
		key := [2]string{[...]string{"hot", "warm", "cold"}[d[0]%3], hex.EncodeToString(d[:])}
		v := ready > 0 && i*ready/n != (i+1)*ready/n
		m[key] = &retireEnt{swapped: v, size: int64(i) + 1}
	}
	return m
}

type fixture struct{ n, r int }

var cases = []fixture{{0, 0}, {8, 0}, {8, 1}, {8, 8}, {16, 16}, {17, 17}, {64, 8}, {64, 17}, {64, 64}, {4096, 8}, {4096, 64}, {4096, 2048}, {4096, 4096}}

func TestMA5042Order(t *testing.T) {
	for _, c := range cases {
		m := layout(c.n, c.r)
		var stock [][2]string
		visit(heap, m, func(k [2]string, _ *retireEnt) { stock = append(stock, k) })
		if len(stock) != c.r {
			t.Fatal(c, len(stock))
		}
		for _, mode := range []kind{stack8, stack16, twoPass} {
			var out [][2]string
			visit(mode, m, func(k [2]string, e *retireEnt) {
				if e != m[k] || !e.swapped {
					t.Fatalf("unexpected retired ledger entry %v", k)
				}
				out = append(out, k)
			})
			if !slices.Equal(stock, out) {
				t.Fatalf("order changed on %+v mode=%d", c, mode)
			}
		}
	}
	t.Logf("MA5042 exact %d shapes across three candidate buffers", len(cases))
}

var totalMA5042 int64

func BenchmarkMA5042ReadyBuffer(b *testing.B) {
	for _, c := range cases {
		if c.n == 0 {
			continue
		}
		m := layout(c.n, c.r)
		for _, data := range []struct {
			mode kind
			text string
		}{{heap, "heap"}, {stack8, "stack8"}, {stack16, "stack16"}, {twoPass, "two-pass"}} {
			b.Run(fmt.Sprintf("N%d_R%d/%s", c.n, c.r, data.text), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					var value int64
					visit(data.mode, m, func(k [2]string, e *retireEnt) { value += e.size + int64(len(k[1])) })
					totalMA5042 = value
				}
			})
		}
	}
}
