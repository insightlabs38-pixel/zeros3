//go:build df33bench && df33oracle

package main

// DF33 research instrument: the value of a second cold pack dictionary (Phase B3).
// go test -tags df33bench,df33oracle -run '^TestDF33MultiOracle$' -timeout 0 .

import (
	"crypto/sha256"
	"encoding/binary"
	"os"
	"slices"
	"strings"
	"testing"
)

// TestDF33MultiOracle (research): what a second pack dictionary is worth. Units are the 64 KiB blocks of the
// family's files (cold blocks restart from the dictionary). D1 = the engine's selection; D2 = COVER over the
// units D1 serves worst; every unit is coded exactly with none, D1 and D2. Reports the single-dictionary
// total, the per-unit oracle over {D1, D2} and the d-mer affinity rule, each with two stored copies per dictionary.
func TestDF33MultiOracle(t *testing.T) {
	corpus := os.Getenv("DF33_CORPUS")
	if corpus == "" {
		t.Skip("DF33_CORPUS unset")
	}
	fams, err := df33Families(corpus)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{}
	for _, f := range strings.Split(os.Getenv("DF33_FAMILIES"), ",") {
		want[f] = true
	}
	for _, f := range fams {
		if !want[f.name] {
			continue
		}
		var units [][]byte
		for _, o := range f.objs {
			data, err := os.ReadFile(o.file)
			if err != nil {
				t.Fatal(err)
			}
			for i := 0; i < len(data); i += 1 << nativeBlockLog {
				units = append(units, data[i:min(len(data), i+1<<nativeBlockLog)])
			}
		}
		batch, read := df33BatchOf(units)
		d1 := selectNativeDict(batch, read, nativeDictMaxBytes)
		if d1 == nil {
			t.Logf("%s: no dictionary", f.name)
			continue
		}
		code := func(d *packDict) []int64 {
			out := make([]int64, len(units))
			parallelForState(len(units), 4, 1, newLZRCEncoder, func(*lzrcEncoder) {}, func(e *lzrcEncoder, i int) {
				if d == nil {
					e.setDict(nil, nil)
				} else if e.dict != len(d.data) {
					e.setDict(d.data, d.model)
				}
				u := units[i]
				if b, ok := e.encodeBlock(nil, u, len(u)-1); ok && lzrcWorthTrying(u) {
					out[i] = int64(len(b))
				} else {
					out[i] = int64(len(u))
				}
			})
			return out
		}
		c0, c1 := code(nil), code(d1)
		// D2: COVER over the half of the units with the least relative gain from D1
		idx := make([]int, len(units))
		for i := range idx {
			idx[i] = i
		}
		gain := func(i int) float64 { return float64(c0[i]-c1[i]) / float64(len(units[i])) }
		slices.SortStableFunc(idx, func(a, b int) int {
			if gain(a) < gain(b) {
				return -1
			} else if gain(a) > gain(b) {
				return 1
			}
			return 0
		})
		var rest [][]byte
		for _, i := range idx[:len(idx)/2] {
			if c0[i] < int64(len(units[i])) {
				rest = append(rest, units[i])
			}
		}
		var tot1, s1 int64 = 0, 2 * int64(len(d1.stream))
		for _, c := range c1 {
			tot1 += c
		}
		for _, size := range []int{packDictMaxBytes, 128 << 10, nativeDictMaxBytes} {
			full := coverPackDict(rest, size)
			d2 := newNativeDict(full, batch)
			if d2 == nil {
				continue
			}
			c2 := code(d2)
			aff1, aff2 := df33Affinity(d1.data), df33Affinity(d2.data)
			var orc, aff int64
			nOrc2, nAff2 := 0, 0
			for i, u := range units {
				orc += min(c1[i], c2[i])
				if c2[i] < c1[i] {
					nOrc2++
				}
				if df33Hits(aff2, u) > df33Hits(aff1, u)*11/10 {
					aff += c2[i]
					nAff2++
				} else {
					aff += c1[i]
				}
			}
			s2 := 2 * int64(len(d2.stream))
			t.Logf("%s units=%d d1=%dK single=%d | d2=%dK oracle=%d (%+.2f%%, %d to d2) affinity=%d (%+.2f%%, %d to d2)", f.name, len(units), len(d1.data)>>10,
				tot1+s1, len(d2.data)>>10, orc+s1+s2, 100*float64(orc+s1+s2-tot1-s1)/float64(tot1+s1), nOrc2, aff+s1+s2, 100*float64(aff+s1+s2-tot1-s1)/float64(tot1+s1), nAff2)
		}
	}
}

func df33BatchOf(units [][]byte) ([]compactCandidate, func([32]byte) ([]byte, error)) {
	m := map[[32]byte][]byte{}
	var b []compactCandidate
	for _, u := range units {
		h := sha256.Sum256(u)
		if _, ok := m[h]; ok {
			continue
		}
		m[h] = u
		b = append(b, compactCandidate{sum: h, size: int64(len(u))})
	}
	return b, func(h [32]byte) ([]byte, error) { return m[h], nil }
}

// df33Affinity is a 2^22-bit set of the 8-mers of a dictionary.
func df33Affinity(d []byte) []uint64 {
	set := make([]uint64, 1<<16)
	for i := 0; i+8 <= len(d); i++ {
		h := binary.LittleEndian.Uint64(d[i:]) * 0x9E3779B97F4A7C15 >> 42
		set[h>>6] |= 1 << (h & 63)
	}
	return set
}

func df33Hits(set []uint64, u []byte) (n int) {
	for i := 0; i+8 <= len(u); i += 4 {
		h := binary.LittleEndian.Uint64(u[i:]) * 0x9E3779B97F4A7C15 >> 42
		if set[h>>6]&(1<<(h&63)) != 0 {
			n++
		}
	}
	return n
}
