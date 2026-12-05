package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestMA80DictionaryTransforms(t *testing.T) {
	if e := hcBrotliEnsureDict(); e != nil {
		t.Fatal(e)
	}
	z, e := os.ReadFile(os.Getenv("MA80_TRANSFORMS"))
	if e != nil {
		t.Fatal(e)
	}
	d := hcBrotliz3_theDict.Load()
	hits := 0
	for _, row := range strings.Split(strings.TrimSpace(string(z)), "\n") {
		f := strings.Fields(row)
		l, _ := strconv.Atoi(f[0])
		n, _ := strconv.Atoi(f[1])
		target := f[2]
		wantCount := 1 << d.sizeBits[l]
		h := sha256.New()
		for k := 0; k < wantCount; k++ {
			at := int(d.offsets[l]) + k*l
			w := d.data[at : at+l]
			for i := 0; i < 121; i++ {
				var scratch [80]byte
				a := hcBrotliz3_transformWord(scratch[:0], w, i)
				_, _ = h.Write([]byte{byte(len(a))})
				_, _ = h.Write(a)
				hits++
			}
		}
		got := fmt.Sprintf("%x", h.Sum(nil))
		if got != target || n != wantCount*121 {
			t.Errorf("length %d: native digest %s, C %s over %d vs %d", l, got, target, wantCount*121, n)
		}
	}
	fmt.Printf("word-transform pairs=%d\n", hits)
}
