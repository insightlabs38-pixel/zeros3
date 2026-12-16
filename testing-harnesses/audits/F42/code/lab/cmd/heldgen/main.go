// heldgen writes held-out generator families that the F42 recognizers do not implement:
// Go math/rand/v2 PCG (DXSM output) and ChaCha8 (a crypto stream, negative only).
package main

import (
	"bufio"
	"encoding/binary"
	"math/rand/v2"
	"os"
	"strconv"
)

func main() {
	seed, _ := strconv.ParseUint(os.Args[2], 10, 64)
	n, _ := strconv.Atoi(os.Args[3])
	var src rand.Source
	switch os.Args[1] {
	case "pcg":
		src = rand.NewPCG(seed, seed^0x9e3779b97f4a7c15)
	case "chacha8":
		var k [32]byte
		binary.LittleEndian.PutUint64(k[:], seed)
		src = rand.NewChaCha8(k)
	default:
		os.Exit(2)
	}
	w := bufio.NewWriter(os.Stdout)
	var b [8]byte
	for n > 0 {
		binary.LittleEndian.PutUint64(b[:], src.Uint64())
		c := min(n, 8)
		w.Write(b[:c])
		n -= c
	}
	w.Flush()
}
