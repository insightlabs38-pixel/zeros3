package main

import (
	"bytes"
	"math"
	"os"
	"testing"
	"time"
)

func TestMA3478FinderReuse(t *testing.T) {
	defer ma3478ReuseFind.Store(false)
	old, base, target := df16History(3478, 900<<10)
	d0, d1 := df25Reloc(3478, 530<<10)
	p0 := (AuthPolicy{}).norm()
	p1 := (AuthPolicy{DeltaDict: true, DeltaCoding: true, noResidual: true}).norm()
	for _, c := range []struct {
		name   string
		base   [][]byte
		target []byte
		p      AuthPolicy
	}{
		{"primed", [][]byte{base, old}, target, p1},
		{"relocation", [][]byte{d0}, d1, p0},
		{"unrelated", [][]byte{base}, genRandomBytes(3478, 512<<10), p0},
	} {
		srcs := df16Srcs(c.base)
		blob, _, err := xdEncodeOpsPol(srcs, df16Match(t, c.base, c.target), c.target, df16Srcs([][]byte{c.target})[0].sha, c.p.xdOpts())
		mustOK(t, err)
		ma3478ReuseFind.Store(false)
		expected, e := xdLZRCRecode(blob, srcs, 0, 0)
		mustOK(t, e)
		rounds := 8
		if os.Getenv("MA3478_RACE") == "1" {
			rounds = 2
		}
		for r := 0; r < rounds; r++ {
			for _, arm := range []int{r % 2, 1 - r%2} {
				ma3478ReuseFind.Store(arm == 1)
				started := time.Now()
				candidate, e := xdLZRCRecode(blob, srcs, 0, 0)
				ns := time.Since(started).Nanoseconds()
				mustOK(t, e)
				if !bytes.Equal(candidate, expected) {
					t.Fatal("recoded envelope changed bytes")
				}
				if r == 0 {
					got, e := df16EngineDecode(candidate, df16HeaderBases(t, candidate, c.base))
					mustOK(t, e)
					if !bytes.Equal(got, c.target) {
						t.Fatal("native published bytes mismatch")
					}
				}
				t.Logf("MA3478 price shape=%s r=%d mode=%d ns=%d before=%d after=%d", c.name, r, arm, ns, len(blob), len(candidate))
			}
		}
	}
	// Test a live dictionary and its restoration after generation rollover.
	for _, dict := range [][]byte{nil, base[:1<<16]} {
		a, b := newLZRCEncoder(), newLZRCEncoder()
		a.setDict(dict, nil)
		b.setDict(dict, nil)
		for i := 0; i < 5; i++ {
			if i == 3 {
				a.gen = math.MaxInt32 - 8
				b.gen = math.MaxInt32 - 8
			}
			src := target[i<<15 : (i+1)<<15]
			ma3478ReuseFind.Store(false)
			aout, aok := a.encodeBlock(nil, src, 2*len(src))
			ma3478ReuseFind.Store(true)
			bout, bok := b.encodeBlock(nil, src, 2*len(src))
			if !aok || !bok || !bytes.Equal(aout, bout) || a.gen != b.gen {
				t.Fatalf("generation %d codec output/state differ", i)
			}
		}
	}
	t.Run("encoder-goldens", TestDF51EncoderGolden)
	t.Run("upstream-xz-golden", TestDF76XZVector)
	t.Log("MA3478 exact unchanged native encoded bytes, decoder outputs, dictionary generations and historical goldens")
}
