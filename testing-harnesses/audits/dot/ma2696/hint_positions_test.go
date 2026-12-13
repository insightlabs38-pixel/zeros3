package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"slices"
	"testing"
)

type ma2696Leaf struct {
	a, b []byte
	i    int
}

func ma2696CompareHints(b testing.TB, width int) []ma2696Leaf {
	b.Helper()
	f, e := os.Open(os.Getenv("MA2696_CMAKE"))
	if e != nil {
		b.Fatal(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		b.Fatal(e)
	}
	defer z.Close()
	tr := tar.NewReader(z)
	boundary := sha256.Sum256([]byte("MA2696 real CMake paths"))
	ns := map[int]*ma2696Leaf{}
	for i := 0; i < 10000; {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			b.Fatal(e)
		}
		if h.Typeflag != tar.TypeReg || h.Size < 1 || h.Size > 16384 {
			continue
		}
		d, e := io.ReadAll(tr)
		if e != nil {
			b.Fatal(e)
		}
		id := projectionLeafNumber(boundary, h.Name)
		l := ns[id]
		if l == nil {
			l = &ma2696Leaf{i: id}
			ns[id] = l
		}
		a := projectionEntryDigest(boundary, h.Name, sha256.Sum256(d))
		if i%5 == 0 {
			a[0] ^= 1
		}
		l.a = append(l.a, a[:width]...)
		if i%11 != 0 {
			q := projectionEntryDigest(boundary, h.Name, sha256.Sum256(d))
			l.b = append(l.b, q[:width]...)
		}
		i++
	}
	var out []ma2696Leaf
	for _, l := range ns {
		if !bytes.Equal(l.a, l.b) {
			out = append(out, *l)
		}
	}
	slices.SortFunc(out, func(a, b ma2696Leaf) int { return a.i - b.i })
	return out
}

func TestMA2696HintMultisetsAndOrderingExact(t *testing.T) {
	r := rand.New(rand.NewPCG(2696, 4))
	for _, w := range []int{4, 32} {
		leaves := ma2696CompareHints(t, w)
		if len(leaves) < 100 {
			t.Fatal(len(leaves))
		}
		for i := 0; i < 1024; i++ {
			l := ma2696Leaf{i: i}
			for j := 0; j < i%18; j++ {
				a := [32]byte{byte(r.IntN(4))}
				l.a = append(l.a, a[:w]...)
			}
			for j := 0; j < (i*13)%19; j++ {
				a := [32]byte{byte(r.IntN(4))}
				l.b = append(l.b, a[:w]...)
			}
			leaves = append(leaves, l)
		}
		var a, b []projectionPosition
		for _, l := range leaves {
			a = append(a, ma2696OldHintPositions(l.a, l.b, w, l.i)...)
			b = appendProjectionHintPositions(b, l.a, l.b, w, l.i)
			a = append(a, ma2696OldHintPositions(l.b, l.a, w, l.i)...)
			b = appendProjectionHintPositions(b, l.b, l.a, w, l.i)
		}
		if !slices.Equal(a, b) {
			t.Fatal("multiset or order changed", w, len(a), len(b))
		}
		t.Logf("MA2696 width=%d leaves=%d positions=%d exact", w, len(leaves), len(a))
	}
}

var ma2696Hints []projectionPosition

func BenchmarkMA2696HintPositions(b *testing.B) {
	for _, w := range []int{4, 32} {
		for _, shape := range []string{"authentic", "larger-control"} {
			rows := ma2696CompareHints(b, w)
			if shape == "larger-control" {
				for i, l := range rows {
					rows[i].a = bytes.Repeat(l.a, 14)
					rows[i].b = bytes.Repeat(l.b, 14)
				}
			}
			for _, on := range []bool{false, true} {
				b.Run(fmt.Sprintf("%d/%s/%t", w, shape, on), func(b *testing.B) {
					b.ReportAllocs()
					for i := 0; i < b.N; i++ {
						var out []projectionPosition
						for _, l := range rows {
							if on {
								out = appendProjectionHintPositions(out, l.a, l.b, w, l.i)
								out = appendProjectionHintPositions(out, l.b, l.a, w, l.i)
							} else {
								out = append(out, ma2696OldHintPositions(l.a, l.b, w, l.i)...)
								out = append(out, ma2696OldHintPositions(l.b, l.a, w, l.i)...)
							}
						}
						ma2696Hints = out
					}
				})
			}
		}
	}
}
