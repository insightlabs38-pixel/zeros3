package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type lr49Real struct{ dir, body, raw string }

func lr49NativeFiles(t testing.TB, d string) []lr49Real {
	t.Helper()
	b, e := os.ReadFile(filepath.Join(os.Getenv(d), "manifest.tsv"))
	if e != nil {
		t.Fatal(e)
	}
	var all []lr49Real
	for _, row := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		f := strings.Split(row, "\t")
		if f[0] == "lz4" {
			all = append(all, lr49Real{d, f[1], f[2]})
		}
	}
	return all
}
func lr49ReadNative(t testing.TB, root, n string) []byte {
	t.Helper()
	b, e := os.ReadFile(filepath.Join(os.Getenv(root), n))
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func TestLR49ActualNativeAnalyze(t *testing.T) {
	for _, root := range []string{"LR49_FIT", "LR49_HELD"} {
		all := lr49NativeFiles(t, root)
		total := 0
		for _, f := range all {
			v, p := lr49ReadNative(t, root, f.raw), lr49ReadNative(t, root, f.body)
			decoded, seq, e := hcLz4z3Decode(v, len(p), hcLz4z3Limits{})
			if e != nil || !bytes.Equal(decoded, p) {
				t.Fatal(f.raw, e)
			}
			recipe := hcLz4z3Analyze(p, seq, true)
			r := recipe.Marshal()
			got, e := recipe.Replay(nil, p, hcLz4z3Limits{})
			if e != nil || !bytes.Equal(got, v) {
				t.Fatalf("%s original compressed block %v", f.raw, e)
			}
			total += len(r)
			fmt.Printf("receipt\t%s\t%d\t%x\n", f.raw, len(r), sha256.Sum256(r))
		}
		fmt.Printf("lane=%s independent_rows=%d recipe_bytes=%d\n", root, len(all), total)
	}
}
func BenchmarkLR49Native(b *testing.B) {
	for _, f := range []lr49Real{{"LR49_FIT", "typescript8192.plain", "typescript8192.l1.lzb"}, {"LR49_FIT", "markdown32768.plain", "markdown32768.l10012.lzb"}, {"LR49_HELD", "sqlite65547.plain", "sqlite65547.l128.lzb"}, {"LR49_HELD", "mapdata285886.plain", "mapdata285886.l10012.lzb"}} {
		p := lr49ReadNative(b, f.dir, f.body)
		w := lr49ReadNative(b, f.dir, f.raw)
		_, seq, e := hcLz4z3Decode(w, len(p), hcLz4z3Limits{})
		if e != nil {
			b.Fatal(e)
		}
		b.Run(f.raw+"/analyze", func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				hcLz4z3Analyze(p, seq, true)
			}
		})
		b.Run(f.raw+"/predict-no-target", func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, ok := hcLz4z3Predict(hcLz4z3PredDefault, p, 1); !ok {
					b.Fatal("predict")
				}
			}
		})
	}
}
