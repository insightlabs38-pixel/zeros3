package main

// Exact owner test helper declarations extracted from zeros3_b5_test.go.
import (
	"bytes"
	"math/rand/v2"
	"slices"
)

func b5Text(seed uint64, n int) []byte {
	r := rand.New(rand.NewPCG(seed, 0xb5))
	vocab := make([]string, 4096)
	for i := range vocab {
		w := make([]byte, 3+r.IntN(9))
		for j := range w {
			w[j] = byte('a' + r.IntN(26))
		}
		vocab[i] = string(w)
	}
	var b bytes.Buffer
	for b.Len() < n {
		for k := r.IntN(10) + 2; k > 0; k-- {
			b.WriteString(vocab[int(r.ExpFloat64()*300)%len(vocab)])
			b.WriteByte(' ')
		}
		b.WriteString("= ")
		b.WriteString(vocab[r.IntN(len(vocab))])
		b.WriteString(";\n")
	}
	return b.Bytes()[:n]
}

func b5Mutate(base []byte, seed uint64, edits int) []byte {
	r := rand.New(rand.NewPCG(seed, 0x5b))
	out := slices.Clone(base)
	for range edits {
		at := r.IntN(len(out))
		switch r.IntN(3) {
		case 0:
			out = slices.Insert(out, at, b5Text(r.Uint64(), 200+r.IntN(2000))...)
		case 1:
			out = slices.Delete(out, at, min(len(out), at+100+r.IntN(1500)))
		default:
			copy(out[at:], b5Text(r.Uint64(), min(len(out)-at, 300)))
		}
	}
	return out
}
