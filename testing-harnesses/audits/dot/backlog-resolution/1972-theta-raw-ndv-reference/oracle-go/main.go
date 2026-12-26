package main

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/apache/datasketches-go/theta"
	"io"
	"os"
	"strconv"
)

func ok(e error) {
	if e != nil {
		panic(e)
	}
}
func main() {
	if len(os.Args) != 5 {
		panic("input output lgk native-or-dash")
	}
	lg, e := strconv.Atoi(os.Args[3])
	ok(e)
	s, e := theta.NewQuickSelectUpdateSketch(theta.WithUpdateSketchLgK(uint8(lg)))
	ok(e)
	f, e := os.Open(os.Args[1])
	ok(e)
	r := bufio.NewReader(f)
	var b []byte
	for {
		var n uint32
		e = binary.Read(r, binary.LittleEndian, &n)
		if e == io.EOF {
			break
		}
		ok(e)
		if cap(b) < int(n) {
			b = make([]byte, n)
		} else {
			b = b[:n]
		}
		_, e = io.ReadFull(r, b)
		ok(e)
		if len(b) == 0 {
			continue
		}
		e = s.UpdateBytes(b)
		if e != nil && !errors.Is(e, theta.ErrDuplicateKey) && !errors.Is(e, theta.ErrHashExceedsTheta) && !errors.Is(e, theta.ErrZeroHashValue) {
			panic(e)
		}
	}
	f.Close()
	s.Trim()
	c := s.CompactOrdered()
	w, e := os.Create(os.Args[2])
	ok(e)
	enc := theta.NewEncoder(w, false); ok(enc.Encode(c))
	ok(w.Close())
	out := map[string]any{"retained": c.NumRetained(), "theta": c.Theta64(), "estimate": c.Estimate()}
	if os.Args[4] != "-" {
		g, e := os.Open(os.Args[4])
		ok(e)
		dec := theta.NewDecoder(theta.DefaultSeed); v, e := dec.Decode(g)
		ok(e)
		g.Close()
		out["native_decoded"] = v.Estimate()
		if v.NumRetained() == 0 && !v.IsEmpty() {
			fmt.Fprintln(os.Stderr, "sample empty")
		}
	}
	ok(json.NewEncoder(os.Stdout).Encode(out))
}
