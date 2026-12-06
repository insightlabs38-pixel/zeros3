package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ma113Files(t testing.TB) []string {
	t.Helper()
	var out []string
	for _, g := range strings.Split(os.Getenv("MA113_CLR"), ":") {
		m, e := filepath.Glob(g)
		if e != nil {
			t.Fatal(e)
		}
		out = append(out, m...)
	}
	if len(out) == 0 {
		t.Skip("set MA113_CLR")
	}
	return out
}
func ma113Capture(t testing.TB, path, dir string) ([]byte, []byte, [][]byte) {
	t.Helper()
	r, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	m, c, e := ma100Managed(filepath.Base(path), r, dir, 0, 12)
	if e != nil {
		t.Fatal(e)
	}
	return r, m, c
}
func TestMA113Getter(t *testing.T) {
	for _, p := range ma113Files(t) {
		orig, meta, parts := ma113Capture(t, p, t.TempDir())
		h := sha256.New()
		cases, reads := 0, 0
		check := func(m []byte, fail, edit, style int) {
			called := 0
			var scratch []byte
			get := func(i int) ([]byte, error) {
				called++
				if i < 0 || i >= len(parts) {
					t.Fatal("get index", i)
				}
				fmt.Fprintf(h, "%d:%d;", called, i)
				if called == fail {
					return nil, errors.New("MA113 getter refused")
				}
				v := parts[i]
				if style == 1 {
					scratch = append(scratch[:0], v...)
					v = scratch
				}
				if called == edit {
					if style == 1 {
						if len(v) > 0 {
							v[0] ^= 1
						}
					} else {
						v = v[:len(v)-1]
					}
				}
				return v, nil
			}
			got, e := repCLDecodeFrom(m, len(parts), get)
			if fail < 0 && edit < 0 && bytes.Equal(meta, m) && (e != nil || !bytes.Equal(got, orig)) {
				t.Fatal(p, e, "ordinary exact output")
			}
			fmt.Fprintf(h, "result:%d:%d:%d:%d:%v:%x\n", fail, edit, style, called, e, sha256.Sum256(got))
			cases++
			reads += called
		}
		for j := range 2 {
			check(meta, -1, -1, j)
			for _, i := range []int{1, max(1, len(parts)/2), len(parts), len(parts) + 1, len(parts) + max(1, len(parts)/2), 2 * len(parts)} {
				check(meta, i, -1, j)
				check(meta, -1, i, j)
			}
		}
		for _, l := range []int{0, 3, 6, 7, max(0, len(meta)-1)} {
			check(meta[:min(l, len(meta))], 0, 0, 1)
		}
		x := bytes.Clone(meta)
		x[0] = '?'
		check(x, 0, 0, 1)
		t.Logf("decode113\t%s\t%d\t%d\t%d\t%x", filepath.Base(p), len(parts), cases, reads, h.Sum(nil))
	}
}

var ma113Decoded []byte

func BenchmarkMA113Decode(b *testing.B) {
	for _, p := range ma113Files(b) {
		orig, m, c := ma113Capture(b, p, b.TempDir())
		for _, mode := range []string{"reuse", "resident"} {
			b.Run(mode+"/"+filepath.Base(p), func(b *testing.B) {
				var scratch []byte
				if mode == "reuse" {
					n := 0
					for _, v := range c {
						n = max(n, len(v))
					}
					scratch = make([]byte, 0, n)
				}
				get := func(i int) ([]byte, error) {
					if mode == "reuse" {
						scratch = append(scratch[:0], c[i]...)
						return scratch, nil
					}
					return c[i], nil
				}
				b.ReportAllocs()
				b.ResetTimer()
				for range b.N {
					var e error
					ma113Decoded, e = repCLDecodeFrom(m, len(c), get)
					if e != nil || len(ma113Decoded) != len(orig) {
						b.Fatal(e)
					}
				}
			})
		}
	}
}

func TestMA113LayoutStreams(t *testing.T) {
	for _, name := range ma113Files(t) {
		_, m, c := ma113Capture(t, name, t.TempDir())
		h := sha256.New()
		var which []int
		for i, x := range c {
			_, s, e := repIXSplitComp(x, repCLNumStreams)
			if e != nil {
				t.Fatal(e)
			}
			if len(s[repCLStL]) != 0 {
				which = append(which, i)
			}
		}
		n := 0
		if len(which) > 0 {
			for _, i := range []int{which[0], which[len(which)/2], which[len(which)-1]} {
				body, ss, e := repIXSplitComp(c[i], repCLNumStreams)
				if e != nil {
					t.Fatal(e)
				}
				v := ss[repCLStL]
				for mode := range 5 {
					copyStreams := append([][]byte(nil), ss...)
					x := bytes.Clone(v)
					switch mode {
					case 0:
						x = x[:len(x)-1]
					case 1:
						x = append(x, 0)
					case 2:
						x = append([]byte{0xfe, 0xff, 0xff, 0x7f}, x[1:]...)
					case 3:
						for j := 0; j < min(12, len(x)); j++ {
							x[j] = 0x80
						}
					case 4:
						x = append(bytes.Repeat([]byte{0x81}, 11), x...)
					}
					copyStreams[repCLStL] = x
					alt := repIXPackComp(body, copyStreams)
					g, e := repCLDecodeFrom(m, len(c), func(j int) ([]byte, error) {
						if j == i {
							return alt, nil
						}
						return c[j], nil
					})
					fmt.Fprintf(h, "%d/%d/%v/%x\n", i, mode, e, sha256.Sum256(g))
					n++
				}
			}
		}
		t.Logf("layoutstream113\t%s\t%d\t%x", filepath.Base(name), n, h.Sum(nil))
	}
}
