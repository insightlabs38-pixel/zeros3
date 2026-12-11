// Q60-1 minimal reproducer: a dead, address-taken, stack-passed argument
// that starts at the frame pointer of a function whose deferred call runs
// during a panic is scanned through _panic.fp, resurrecting freed objects.
package main

import (
	"fmt"
	"os"
	"runtime"
)

type big struct {
	pad0 [16]int
	m    map[string]bool // only reference to the map
	pad1 [32]int
}

var sink any

//go:noinline
func use(b *big) int { return len(b.m) } // makes the argument a stack object

func churn(n int) {
	for i := 0; i < n; i++ {
		sink = make([]*int, 6) // 48-byte pointerful objects: reuse the map header's size class
	}
}

//go:noinline
func mk(i int) big {
	b := big{m: make(map[string]bool)}
	for j := 0; j < 8; j++ {
		b.m[fmt.Sprint(i, j)] = true
	}
	return b
}

//go:noinline
func f(rr big, withPanic bool) (n int) {
	defer func() { churn(20000) }() // runs during the panic; allocates, so GC scans this stack
	n = use(&rr)                     // last use: rr is dead from here on
	g(withPanic)
	return n
}

//go:noinline
func g(withPanic bool) {
	churn(20000) // rr is dead and unscanned here: GC frees its map
	runtime.GC()
	if withPanic {
		panic("simulated crash")
	}
}

func run(i int, withPanic bool) {
	defer func() { recover() }()
	f(mk(i), withPanic)
}

func main() {
	withPanic := len(os.Args) < 2 || os.Args[1] != "nopanic"
	for i := 0; i < 2000; i++ {
		run(i, withPanic)
	}
	fmt.Println("ok", withPanic)
}
