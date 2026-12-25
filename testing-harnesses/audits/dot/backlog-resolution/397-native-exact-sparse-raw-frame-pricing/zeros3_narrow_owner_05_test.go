package main

// Exact owner test helper declarations extracted from zeros3_df16_test.go.
import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"crypto/sha256"
	"slices"
	"testing"
)

func df16History(seed uint64, n int) (older, base, target []byte) {
	r := rand.New(rand.NewPCG(seed, 16))
	words := []string{"compat", "support", "version_added", "flags", "status", "deprecated", "standard_track", "experimental", "notes", "partial_implementation"}
	rec := func(i int) string {
		return fmt.Sprintf(`{"id":%d,"%s":{"chrome":"%d","firefox":"%d","%s":%t},"%s":"%s_%d"},`, i, words[r.IntN(len(words))], r.IntN(120), r.IntN(120),
			words[r.IntN(len(words))], r.IntN(2) == 0, words[r.IntN(len(words))], words[r.IntN(len(words))], r.IntN(900))
	}
	var b bytes.Buffer
	for i := 0; b.Len() < n; i++ {
		b.WriteString(rec(i))
	}
	base = b.Bytes()
	mut := func(src []byte, edits int) []byte {
		out := slices.Clone(src)
		for k := 0; k < edits; k++ {
			at := r.IntN(len(out) - 64)
			switch r.IntN(3) {
			case 0:
				out[at] = '0' + byte(r.IntN(10))
			case 1:
				out = slices.Concat(out[:at], []byte(rec(100000+k)), out[at:])
			default:
				out = slices.Concat(out[:at], out[at+r.IntN(40)+1:])
			}
		}
		return out
	}
	older = mut(base, len(base)/2000)
	target = mut(base, len(base)/600)
	return
}

func df16Match(t testing.TB, bases [][]byte, target []byte) []xdOp {
	x, err := dwDcoreBuildIndex(bases[:1], dwDcoreDefaultParams())
	mustOKTB(t, err)
	ops := x.Match(target)
	for k := 1; k < len(bases); k++ {
		xk, err := dwDcoreBuildIndex(bases[k:k+1], dwDcoreDefaultParams())
		mustOKTB(t, err)
		ops, _ = authRefine(ops, xk, k)
	}
	return xdFromDw(ops)
}

func df16Srcs(bases [][]byte) []xdSrc {
	var s []xdSrc
	for _, b := range bases {
		s = append(s, xdSrc{sha256.Sum256(b), b})
	}
	return s
}

func df16HeaderBases(t testing.TB, blob []byte, bases [][]byte) [][]byte {
	h, _, err := xdParseHeader(blob)
	mustOKTB(t, err)
	var out [][]byte
	for _, r := range h.bases {
		for _, b := range bases {
			if sha256.Sum256(b) == r.SHA {
				out = append(out, b)
			}
		}
	}
	return out
}
