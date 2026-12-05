package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type ma83File struct{ wire, plain string }

func ma83Read(t testing.TB, n string) []byte {
	t.Helper()
	b, e := os.ReadFile(filepath.Join(os.Getenv("MA83_STREAMS"), n))
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func ma83Manifest(t testing.TB) []ma83File {
	var p []ma83File
	for _, x := range strings.Split(strings.TrimSpace(string(ma83Read(t, "manifest.tsv"))), "\n") {
		f := strings.Split(x, "\t")
		p = append(p, ma83File{f[0], f[1]})
	}
	return p
}
func TestMA83NativeStreams(t *testing.T) {
	n, blocks := 0, 0
	for _, f := range ma83Manifest(t) {
		w, p := ma83Read(t, f.wire), ma83Read(t, f.plain)
		d, r, s, e := hcLz4z3AnalyzeFrames(w, hcLz4z3Limits{})
		if e != nil || !bytes.Equal(p, d) {
			t.Fatalf("%s analyze %v", f.wire, e)
		}
		var z bytes.Buffer
		if e = hcLz4z3ReplayFrames(&z, r, bytes.NewReader(d), hcLz4z3Limits{}); e != nil || !bytes.Equal(z.Bytes(), w) {
			t.Fatalf("%s replay %v", f.wire, e)
		}
		fmt.Printf("receipt\t%s\t%d\t%d\t%d\t%d\t%d\t%x\n", f.wire, len(r), s.Blocks, s.Predicted, s.Hybrid, s.Explicit, sha256.Sum256(r))
		n++
		blocks += s.Blocks
	}
	fmt.Printf("exact streams=%d blocks=%d\n", n, blocks)
}
func BenchmarkMA83Streams(b *testing.B) {
	for _, f := range []ma83File{{"checker.25093.ext0.lz4", "checker.plain"}, {"checker.63391.ext0.lz4", "checker.plain"}, {"checker.25093.ext9.lz4", "checker.plain"}, {"checker.25093.mixHC.lz4", "checker.plain"}, {"sqlite.25093.ext0.lz4", "sqlite.plain"}} {
		w, p := ma83Read(b, f.wire), ma83Read(b, f.plain)
		d, r, _, e := hcLz4z3AnalyzeFrames(w, hcLz4z3Limits{})
		if e != nil || !bytes.Equal(d, p) {
			b.Fatal(e)
		}
		b.Run(f.wire+"/analyze", func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, _, _, e := hcLz4z3AnalyzeFrames(w, hcLz4z3Limits{}); e != nil {
					b.Fatal(e)
				}
			}
		})
		b.Run(f.wire+"/replay", func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if e := hcLz4z3ReplayFrames(io.Discard, r, bytes.NewReader(p), hcLz4z3Limits{}); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
