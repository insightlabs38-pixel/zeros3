package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestMA80SelectedCodecExactness(t *testing.T) {
	if e := hcBrotliEnsureDict(); e != nil {
		t.Fatal(e)
	}
	read := func(root, name string) []byte {
		p, e := os.ReadFile(filepath.Join(os.Getenv(root), name))
		if e != nil {
			t.Fatal(e)
		}
		return p
	}
	fixtures := 0
	check := func(root, body, compressed string) {
		expected, payload := read(root, body), read(root, compressed)
		z, tr, e := hcBrotliz3DecodeTrace(payload, len(expected))
		if e != nil || !bytes.Equal(z, expected) || tr == nil {
			t.Fatalf("%s traced %v", compressed, e)
		}
		got, e := hcBrotliz3Decode(payload, len(expected))
		if e != nil || !bytes.Equal(got, expected) {
			t.Fatalf("%s ordinary %v", compressed, e)
		}
		if len(expected) > 0 {
			_, e := hcBrotliz3Decode(payload, len(expected)-1)
			if e != hcBrotliz3ErrLimit {
				t.Fatalf("%s bounds %v", compressed, e)
			}
		}
		fullAgain, tr2, e := hcBrotliz3DecodeTrace(payload, len(expected))
		if e != nil || !bytes.Equal(fullAgain, expected) || !reflect.DeepEqual(tr, tr2) {
			t.Fatalf("%s repeat trace differs", compressed)
		}
		fixtures++
	}
	for _, row := range strings.Split(strings.TrimSpace(string(read("MA80_LR_FIXTURES", "manifest.tsv"))), "\n") {
		x := strings.Split(row, "\t")
		if x[0] == "br" {
			check("MA80_LR_FIXTURES", x[1], x[2])
		}
	}
	for _, row := range strings.Split(strings.TrimSpace(string(read("MA80_CORPUS", "additional.tsv"))), "\n") {
		x := strings.Split(row, "\t")
		check("MA80_CORPUS", x[0], x[1])
	}
	fmt.Printf("actual selected Decode and DecodeTrace exact fixtures=%d\n", fixtures)
}
func BenchmarkMA80TrueRelease(b *testing.B) {
	if e := hcBrotliEnsureDict(); e != nil {
		b.Fatal(e)
	}
	root := os.Getenv("MA80_CORPUS")
	for _, name := range []string{"random-stored", "repeat-period1", "long-ts", "dictionary-text", "metadata-flush"} {
		v, e := os.ReadFile(filepath.Join(root, name+".br"))
		if e != nil {
			b.Fatal(e)
		}
		p, e := os.Stat(filepath.Join(root, name+".plain"))
		if e != nil {
			b.Fatal(e)
		}
		n := int(p.Size())
		for _, tr := range []bool{false, true} {
			b.Run(fmt.Sprintf("%s/traced=%t", name, tr), func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(n))
				for i := 0; i < b.N; i++ {
					var z []byte
					var e error
					if tr {
						z, _, e = hcBrotliz3DecodeTrace(v, n)
					} else {
						z, e = hcBrotliz3Decode(v, n)
					}
					if e != nil || len(z) != n {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
