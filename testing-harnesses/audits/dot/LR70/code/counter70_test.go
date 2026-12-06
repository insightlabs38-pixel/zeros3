package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
)

func TestLR70Counterfactual(t *testing.T) {
	fmt.Println("COUNTER\tfile\tshape\tcodec\tseed1\tseed2\tbytes\tSHA")
	for _, x := range corpus70(t) {
		if !strings.HasSuffix(x.Name, "4.14.0.dll") && !strings.HasSuffix(x.Name, "13.0.4.dll") && !strings.HasSuffix(x.Name, "16.3.0.dll") && !strings.HasSuffix(x.Name, "3.29.3.dll") {
			continue
		}
		for _, seeds := range [][2]uint64{{70, 16384}, {180, 985}, {335, 46}} {
			rng := rand.New(rand.NewPCG(seeds[0], seeds[1]))
			fs := bytes.Split(x.Raw, []byte{0})
			rng.Shuffle(len(fs), func(i, j int) { fs[i], fs[j] = fs[j], fs[i] })
			bs := [][]byte{x.Raw, bytes.Join(fs, []byte{0})}
			for i, b := range bs {
				for j, n := range []string{"zlib", "column", "deltasort"} {
					payload := b
					if j > 0 {
						payload = writeCols70(b, j == 2, false, false)
					}
					enc, e := comp70(payload, nil)
					if e != nil {
						t.Fatal(e)
					}
					back, e := uncomp70(enc, nil, 8*len(b)+64)
					if e != nil {
						t.Fatal(e)
					}
					if j > 0 {
						back, e = readCols70(back, len(b), j == 2, false, false)
					}
					if e != nil || !bytes.Equal(back, b) {
						t.Fatal(x.Name, n, e)
					}
					fmt.Printf("COUNTER\t%s\t%s\t%s\t%d\t%d\t%d\t%x\n", x.Name, []string{"authentic", "permuted"}[i], n, seeds[0], seeds[1], len(enc)+53, sha70(back))
				}
			}
		}
	}
}
