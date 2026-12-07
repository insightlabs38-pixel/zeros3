package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func ma455Stock(t *repZShuffTable, data, out []byte) error {
	r, err := repZSnewRevReader(data)
	if err != nil {
		return err
	}
	for i := range out {
		e := t.dec[r.peek(t.maxBits)]
		if !r.skip(int(e.nb)) {
			return repZScorrupt("huffman stream overrun")
		}
		out[i] = e.sym
	}
	if r.pos != 0 {
		return repZScorrupt("huffman stream has %d unused bits", r.pos)
	}
	return nil
}

type ma455Part struct {
	tree *repZShuffTable
	data []byte
	n    int
}

func ma455Corpus(t testing.TB, family string, level int) (p []byte, parts []ma455Part, tables map[*repZSfseTable]bool) {
	t.Helper()
	root := os.Getenv("MA455_INPUT")
	if root == "" {
		t.Fatal("set MA455_INPUT")
	}
	p, e := os.ReadFile(filepath.Join(root, fmt.Sprintf("%s-%d.zst", family, level)))
	if e != nil {
		t.Fatal(e)
	}
	hpos := 4 + repZSfhdLen(p[4])
	fh, e := repZSparseFrameHeader(p[4:hpos], (repZSLimits{}).fill())
	if e != nil {
		t.Fatal(e)
	}
	tables = map[*repZSfseTable]bool{}
	var st repZScodingState
	for pos := hpos; ; {
		v := int(p[pos]) | int(p[pos+1])<<8 | int(p[pos+2])<<16
		pos += 3
		typ, size := repZSBlockType((v>>1)&3), v>>3
		if typ == repZSBlockRLE {
			size = 1
		}
		if typ == repZSBlockCompressed {
			h, e := repZSscanBlock(&st, p[pos:pos+size], fh.blockMax())
			if e != nil {
				t.Fatal(e)
			}
			for _, f := range h.seq.tabs {
				if f != nil {
					tables[f] = true
				}
			}
			l := h.lit
			if l.streams == 1 && l.tree != nil {
				parts = append(parts, ma455Part{l.tree, l.body, l.regen})
			}
			if l.streams == 4 {
				j, b := l.body[:6], l.body[6:]
				seg := (l.regen + 3) / 4
				for i, q := 0, 0; i < 4; i++ {
					n, nout := len(b)-q, l.regen-3*seg
					if i < 3 {
						n, nout = int(j[2*i])|int(j[2*i+1])<<8, seg
					}
					parts = append(parts, ma455Part{l.tree, b[q : q+n], nout})
					q += n
				}
			}
		}
		pos += size
		if v&1 != 0 {
			break
		}
	}
	if len(parts) == 0 {
		t.Fatal("missing actual Huffman parts")
	}
	return
}

func ma455Each(f func(string, int)) {
	for _, family := range []string{"lua", "nginx", "zlib", "curl"} {
		for _, level := range []int{3, 9} {
			f(family, level)
		}
	}
}

func TestMA455Entropy(t *testing.T) {
	ma455Each(func(family string, level int) {
		t.Run(fmt.Sprintf("%s/%d", family, level), func(t *testing.T) {
			p, parts, tabs := ma455Corpus(t, family, level)
			total := 0
			for _, x := range parts {
				total += x.n
				for _, n := range []int{0, 1, x.n / 2, max(0, x.n-1), x.n, x.n + 1} {
					a, b := make([]byte, n), make([]byte, n)
					ea, eb := ma455Stock(x.tree, x.data, a), x.tree.decodeStream(x.data, b)
					if fmt.Sprint(ea) != fmt.Sprint(eb) || !bytes.Equal(a, b) {
						t.Fatalf("output length %d vs %d: %v, %v", n, x.n, ea, eb)
					}
				}
			}
			var plain, units, again bytes.Buffer
			r, e := repZSParse(bytes.NewReader(p), &plain, &units, repZSOptions{NoSeqModel: true})
			if e != nil {
				t.Fatal(e)
			}
			expect, e := os.ReadFile(filepath.Join(os.Getenv("MA455_INPUT"), family+".tar"))
			if e != nil || !bytes.Equal(plain.Bytes(), expect) {
				t.Fatalf("plaintext mismatch: %v", e)
			}
			if _, e = repZSReplaySkeleton(&again, r.Skeleton, &units, &plain); e != nil || !bytes.Equal(again.Bytes(), p) {
				t.Fatalf("replay mismatch %v", e)
			}
			dense, sparse := 0, 0
			for f := range tabs {
				dense += 2 * len(f.counts) * len(f.dec)
				for _, n := range f.counts {
					if n != 0 {
						sparse += 2 * len(f.dec)
					}
				}
			}
			t.Logf("parts=%d literals=%d distinct_fse_tables=%d dense_B=%d active_rows_B=%d stats=%+v", len(parts), total, len(tabs), dense, sparse, r.Stats)
		})
	})
}

func BenchmarkMA455Entropy(b *testing.B) {
	ma455Each(func(family string, level int) {
		p, parts, _ := ma455Corpus(b, family, level)
		b.Run(fmt.Sprintf("Huff/%s/%d", family, level), func(b *testing.B) {
			total, maxN := 0, 0
			for _, x := range parts {
				total += x.n
				maxN = max(maxN, x.n)
			}
			out := make([]byte, maxN)
			b.SetBytes(int64(total))
			for b.Loop() {
				for _, x := range parts {
					if e := x.tree.decodeStream(x.data, out[:x.n]); e != nil {
						b.Fatal(e)
					}
				}
			}
		})
		b.Run(fmt.Sprintf("Parse/%s/%d", family, level), func(b *testing.B) {
			b.SetBytes(int64(len(p)))
			for b.Loop() {
				if _, e := repZSParse(bytes.NewReader(p), io.Discard, nil, repZSOptions{NoSeqModel: true}); e != nil {
					b.Fatal(e)
				}
			}
		})
	})
}
