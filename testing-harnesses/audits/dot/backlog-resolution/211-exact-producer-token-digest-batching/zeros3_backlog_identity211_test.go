package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"go/scanner"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func rgSourceDigestLegacy211(src []byte) [32]byte {
	for _, name := range []string{"rgProducerSums", "rgProducerSource"} {
		begin, end := []byte("// BEGIN "+name+"\n"), []byte("\n// END "+name)
		if i := bytes.Index(src, begin); i >= 0 {
			if j := bytes.Index(src[i:], end); j >= 0 {
				src = append(slices.Clip(src[:i+len(begin)]), src[i+j:]...)
			}
		}
	}
	fset := token.NewFileSet()
	var sc scanner.Scanner
	var bad bool
	sc.Init(fset.AddFile("zeros3.go", -1, len(src)), src, func(token.Position, string) { bad = true }, 0)
	h := sha256.New()
	var b []byte
	for {
		_, tok, lit := sc.Scan()
		if tok == token.EOF {
			break
		}
		if tok == token.SEMICOLON {
			lit = ""
		}
		b = append(b[:0], byte(tok), byte(tok>>8))
		b = binary.AppendUvarint(b, uint64(len(lit)))
		h.Write(append(b, lit...))
	}
	var out [32]byte
	if bad {
		return out // unscannable: never equal to a generated digest
	}
	h.Sum(out[:0])
	return out
}

func TestBacklogIdentity211Exact(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	src, e := os.ReadFile(filepath.Join(root, "base143", "zeros3.go"))
	if e != nil {
		t.Fatal(e)
	}
	cases := map[string][]byte{
		"owner": src, "embedded": rgEmbeddedSource,
		"comment":      append(bytes.Clone(src), []byte("\n// commentary only\n")...),
		"adjacent":     []byte("package main\n// BEGIN rgProducerSums\n// END rgProducerSums\n// BEGIN rgProducerSource\n// END rgProducerSource\nvar x=1"),
		"malformed":    []byte("package main\nvar x = \"unterminated"),
		"semi":         []byte("package p; var x=1; var _=x"),
		"unicode":      []byte("package p\nvar 世界=\"字\"\n"),
		"huge-literal": []byte("package p\nvar a=\"" + strings.Repeat("aβ", 1<<18) + "\"\n"),
		"missing-end":  []byte("package p\n// BEGIN rgProducerSource\nvar x=3\n"),
	}
	for name, b := range cases {
		t.Run(name, func(t *testing.T) {
			original := bytes.Clone(b)
			want := rgSourceDigestLegacy211(b)
			got := rgSourceDigest(b)
			if got != want || !bytes.Equal(b, original) {
				t.Fatal("digest or input changed", got, want)
			}
		})
	}
}
func TestBacklogIdentity211Costs(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	src, e := os.ReadFile(filepath.Join(root, "base143", "zeros3.go"))
	if e != nil {
		t.Fatal(e)
	}
	for _, x := range []struct {
		name string
		b    []byte
	}{{"owner", src}, {"embedded", rgEmbeddedSource}} {
		want := rgSourceDigestLegacy211(x.b)
		for rep := 0; rep < 5; rep++ {
			for _, newer := range []bool{rep%2 == 0, rep%2 != 0} {
				f := rgSourceDigestLegacy211
				if newer {
					f = rgSourceDigest
				}
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				at := time.Now()
				got := f(x.b)
				wall := time.Since(at)
				runtime.ReadMemStats(&b)
				if got != want {
					t.Fatal("token hash mismatch")
				}
				t.Logf("source=%s candidate=%t rep=%d wall=%s alloc_bytes=%d allocations=%d sum=%x", x.name, newer, rep, wall, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, got)
			}
		}
	}
}

func TestBacklogIdentity211Concurrent(t *testing.T) {
	src := bytes.Clone(rgEmbeddedSource)
	original := bytes.Clone(src)
	want := rgSourceDigestLegacy211(src)
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 2 {
				if got := rgSourceDigest(src); got != want {
					t.Errorf("digest differs")
				}
			}
		}()
	}
	wg.Wait()
	if !bytes.Equal(src, original) {
		t.Fatal("source modified")
	}
}
