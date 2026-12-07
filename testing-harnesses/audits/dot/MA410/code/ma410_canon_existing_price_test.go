package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"slices"
	"testing"
	"time"
)

func TestMA410CanonicalPrice(t *testing.T) {
	for _, mixed := range []bool{false, true} {
		t.Run(fmt.Sprint(mixed), func(t *testing.T) {
			l := newAuthLab(t)
			var content []byte
			for i := range 16 {
				var b []byte
				if mixed && i%2 == 1 {
					b = b7Rand(uint64(41000+i), 128<<10)
				} else {
					b = b5Text(uint64(4100+i), 128<<10)
				}
				content = append(content, b...)
			}
			sha := sha256.Sum256(content)
			f, e := os.CreateTemp(t.TempDir(), "stream")
			if e != nil {
				t.Fatal(e)
			}
			defer f.Close()
			if _, e = f.Write(content); e != nil {
				t.Fatal(e)
			}
			l.put("previous", content)
			l.reclaim()
			r := newCDCChunker(bytes.NewReader(content))
			var records int
			for {
				c, e := r.nextView()
				if e == io.EOF {
					break
				}
				if e != nil {
					t.Fatal(e)
				}
				n, e := l.s.casStat(sha256.Sum256(c))
				if e != nil || n != int64(len(c)) {
					t.Fatal("fixture lacks staged chunk", e)
				}
				records++
			}
			if records < 2 {
				t.Fatal("not a multi-chunk stream")
			}
			for _, older := range []bool{true, false} {
				var want []int64
				var wantLen []int64
				for j, n := range []bool{false, true, true, false, false, true, false, true} {
					params := OptimizePolicy{AuthPolicy: AuthPolicy{PriceCurrentStorage: older}}
					g := &rgGraph{s: l.s, pol: params, cid: map[[32]byte]int32{}, block: 4096}
					wrap := &rgNode{obj: &authObj{bucket: "mybucket", key: "test"}}
					nd := &rgNode{sha: sha, size: int64(len(content))}
					c := &repCanon{SHA: sha, Size: int64(len(content)), File: f}
					call := g.ma410Original
					if n {
						call = g.canonAttach
					}
					tok := time.Now()
					if e := call(nd, wrap, c); e != nil {
						t.Fatal(e)
					}
					elapsed := time.Since(tok)
					if j == 0 {
						want = slices.Clone(g.cphys)
						wantLen = slices.Clone(g.clen)
					} else if !slices.Equal(want, g.cphys) || !slices.Equal(wantLen, g.clen) {
						t.Fatal("prices differ")
					}
					if len(nd.obj.man.Chunks) != records {
						t.Fatal("manifest differs")
					}
					g.s.canon.set(sha, nil)
					t.Logf("MA410 mixed %t current %t reordered %t iteration %d records %d elapsed_us %d", mixed, older, n, j, records, elapsed.Microseconds())
				}
			}
		})
	}
}
