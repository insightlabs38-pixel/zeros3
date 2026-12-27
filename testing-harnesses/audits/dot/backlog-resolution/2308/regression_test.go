package main

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash"
	"io"
	"os"
	"reflect"
	"testing"
	"time"
)

type quietDF2308 struct{}

func (quietDF2308) BeginBlock(*repDFBlock) error    { return nil }
func (quietDF2308) Token(repDFToken) error          { return nil }
func (quietDF2308) StoredData([]byte) error         { return nil }
func (quietDF2308) EndBlock(*repDFBlock, int) error { return nil }

type proofDF2308 struct {
	win           *repDFWindow
	plain, tokens hash.Hash
}

func (p *proofDF2308) BeginBlock(*repDFBlock) error { return nil }
func (p *proofDF2308) Token(t repDFToken) error {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], uint32(t))
	p.tokens.Write(b[:])
	n := 1
	if !t.IsLiteral() {
		n = t.Length()
	}
	p.plain.Write(p.win.Read(p.win.n-int64(n), p.win.n))
	return nil
}
func (p *proofDF2308) StoredData(b []byte) error       { p.plain.Write(b); return nil }
func (p *proofDF2308) EndBlock(*repDFBlock, int) error { return nil }

type sinkDF2308 struct {
	plain bytes.Buffer
	units [][]byte
}

func (s *sinkDF2308) Plain(b []byte) error { _, e := s.plain.Write(b); return e }
func (s *sinkDF2308) Unit(i int, b []byte) error {
	if i != len(s.units) {
		return fmt.Errorf("unit order")
	}
	s.units = append(s.units, bytes.Clone(b))
	return nil
}
func TestBacklogNativeContiguousRing2308(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	elf, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go")
	must(e)
	type sample struct {
		name      string
		raw, wire []byte
	}
	var cases []sample
	for _, s := range []struct {
		name string
		p    []byte
	}{{"owner", src[:2<<20]}, {"ELF", elf[:2<<20]}, {"repeat", bytes.Repeat(src[1000:1000+32768], 64)}} {
		for _, l := range []int{1, 6, 9} {
			var z bytes.Buffer
			c, e := flate.NewWriter(&z, l)
			must(e)
			_, e = c.Write(s.p)
			must(e)
			must(c.Close())
			cases = append(cases, sample{fmt.Sprintf("%s/%d", s.name, l), s.p, z.Bytes()})
		}
	}
	g, e := os.ReadFile("/tmp/zs-resume/studies/2229/layer.tar.gz")
	must(e)
	zr, e := gzip.NewReader(bytes.NewReader(g))
	must(e)
	p, e := io.ReadAll(zr)
	must(e)
	must(zr.Close())
	hd, e := repDFGzipHeader(bytes.NewReader(g))
	must(e)
	cases = append(cases, sample{"public-OCI", p, g[len(hd):]})
	for _, s := range cases {
		t.Run(s.name, func(t *testing.T) {
			for _, size := range []int{32768, 131072} {
				var wantRes *repDFStreamResult
				var wantTokens, wantRing []byte
				for arm := 0; arm < 2; arm++ {
					w := repDFNewWindow(size)
					h := &proofDF2308{w, sha256.New(), sha256.New()}
					var r *repDFStreamResult
					if arm == 0 {
						r, e = stockStreamParse2308(bytes.NewReader(s.wire), w, h, repDFOptions{MaxOutput: 16 << 20})
					} else {
						r, e = repDFStreamParse(bytes.NewReader(s.wire), w, h, repDFOptions{MaxOutput: 16 << 20})
					}
					must(e)
					if r.Plain != int64(len(s.raw)) || [32]byte(h.plain.Sum(nil)) != sha256.Sum256(s.raw) {
						t.Fatal("exact native plaintext", arm)
					}
					if arm == 0 {
						wantRes, wantTokens, wantRing = r, h.tokens.Sum(nil), bytes.Clone(w.buf)
					} else if !reflect.DeepEqual(r, wantRes) || !bytes.Equal(h.tokens.Sum(nil), wantTokens) || !bytes.Equal(w.buf, wantRing) {
						t.Fatal("exact full native parser result")
					}
				}
				for rep := 0; rep < 3; rep++ {
					for j := 0; j < 2; j++ {
						arm := (rep + j) % 2
						w := repDFNewWindow(size)
						start := time.Now()
						var r *repDFStreamResult
						if arm == 0 {
							r, e = stockStreamParse2308(bytes.NewReader(s.wire), w, quietDF2308{}, repDFOptions{MaxOutput: 16 << 20})
						} else {
							r, e = repDFStreamParse(bytes.NewReader(s.wire), w, quietDF2308{}, repDFOptions{MaxOutput: 16 << 20})
						}
						wall := time.Since(start)
						must(e)
						if !reflect.DeepEqual(r, wantRes) || !bytes.Equal(w.buf, wantRing) {
							t.Fatal("timed native result")
						}
						t.Logf("size=%d arm=%d rep=%d raw=%d tokens=%d wall=%s", size, arm, rep, len(s.raw), r.Tokens, wall)
					}
				}
			}
		})
	}
	// Complete ordinary native representation encoding/reconstruction, including
	// actual stream unit output and independent original compressed wire.
	for _, raw := range [][]byte{src[:128<<10], elf[:128<<10]} {
		var z bytes.Buffer
		c, e := flate.NewWriter(&z, 6)
		must(e)
		_, e = c.Write(raw)
		must(e)
		must(c.Close())
		for _, workers := range []int{1, 3} {
			out := &sinkDF2308{}
			st, rest, e := repIREncodeStream(bytes.NewReader(z.Bytes()), repIRStreamConfig{Target: 16384, Profile: 0, Workers: workers}, out)
			must(e)
			if len(rest) != 0 || !bytes.Equal(out.plain.Bytes(), raw) {
				t.Fatal("full native representation source")
			}
			var rebuilt bytes.Buffer
			must(repIRReconstructStream(&rebuilt, st.Skeleton, func(i int) ([]byte, error) { return out.units[i], nil }, bytes.NewReader(out.plain.Bytes()), repIRStreamDecodeOptions{Workers: workers}))
			if !bytes.Equal(rebuilt.Bytes(), z.Bytes()) {
				t.Fatal("exact native original wire")
			}
			t.Logf("actual native full worker=%d units=%d exact_sha=%x", workers, st.Units, sha256.Sum256(rebuilt.Bytes()))
		}
	}
}
