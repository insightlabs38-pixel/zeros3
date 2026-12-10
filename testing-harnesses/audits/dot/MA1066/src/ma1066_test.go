package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand"
	"testing"
)

func TestMA1066NarrowWindow(t *testing.T) {
	for _, d := range []ncNumcoreDType{ncNumcoreDF16, ncNumcoreDBF16} {
		const n = 16384
		p, tgt := make([]byte, n*2), make([]byte, n*2)
		rnd := rand.New(rand.NewSource(66377))
		for i := range n {
			x := uint16(rnd.Uint32())
			y := x
			if i%7 != 0 {
				y += uint16(rnd.Intn(13) - 6)
			}
			binary.LittleEndian.PutUint16(p[2*i:], x)
			binary.LittleEndian.PutUint16(tgt[2*i:], y)
		}
		// Raw half words here include normal, zero, subnormal and nonfinite
		// patterns; the oracle is the existing widened reconstruction.
		pred := ncNumcoreBase{DT: d, Data: p}
		res := ncNumcoreMakeResidual(ncNumcoreRKey, 2, tgt, p)
		pack := ncNumcoreNRCEncode(d, res, p)
		tr := &ncNumcoreTDir{DT: ncNumcoreDF32, Win: n}
		wd := &ncNumcoreWDir{Mode: ncNumcoreMPred, Coder: ncNumcoreCNRC, PLen: int64(len(pack)), Narrow: d}
		base := func(context.Context, int64, int) (ncNumcoreBase, error) { return pred, nil }
		expected := ncNumcoreWiden(tgt, d)
		for _, m := range []int64{7} {

			out := make([]byte, n*4)
			if e := ncNumcore_rebuild(context.Background(), tr, wd, 0, pack, out, base, nil); e != nil || !bytes.Equal(out, expected) {
				t.Fatalf("d=%d m=%d parity %v", d, m, e)
			}

		}
	}
}

var _ = fmt.Sprintf
var _ = math.Float32bits
