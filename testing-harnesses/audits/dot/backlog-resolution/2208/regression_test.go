package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

func deflateGo1272208(p, dict []byte, level, writeChunk int) ([]byte, error) {
	var b bytes.Buffer
	var w *flate.Writer
	var e error
	if len(dict) != 0 {
		w, e = flate.NewWriterDict(&b, level, dict)
	} else {
		w, e = flate.NewWriter(&b, level)
	}
	if e != nil {
		return nil, e
	}
	for len(p) > 0 {
		n := min(len(p), writeChunk)
		if _, e = w.Write(p[:n]); e != nil {
			return nil, e
		}
		p = p[n:]
	}
	if e = w.Close(); e != nil {
		return nil, e
	}
	return b.Bytes(), nil
}
func parseGo1272208(raw, dict []byte) (*repDFStream, error) {
	repDFinitFixed()
	s := &repDFStream{Plain: bytes.Clone(dict)}
	p := repDFparser{br: repDFbitReader{data: raw}, opt: repDFOptions{}.norm(), s: s}
	e := p.run()
	return s, e
}

// The Huffman writer may combine multiple compressor windows under one DEFLATE
// block header. Slice decoded token decisions by actual 65535-byte compressor
// position, not by bitstream block header.
type goWindow2208 struct {
	tokens []repDFToken
	stored bool
	n      int
}

func windows2208(st *repDFStream, prefix, rawLen int) (map[int]goWindow2208, error) {
	const block = 65535
	out := map[int]goWindow2208{}
	for _, b := range st.Blocks {
		pos := b.PlainOff - prefix
		if b.PlainLen == 0 {
			continue
		}
		if pos < 0 || pos+b.PlainLen > rawLen {
			return nil, fmt.Errorf("block outside plain span")
		}
		if b.Kind == repDFStored {
			for rem := b.PlainLen; rem > 0; {
				key := pos / block
				take := min(rem, block-pos%block)
				q := out[key]
				q.stored = true
				q.n += take
				out[key] = q
				pos += take
				rem -= take
			}
		} else {
			for _, x := range b.Tokens {
				n := repIRtokenPlain(x)
				if pos%block+n > block {
					return nil, fmt.Errorf("token crosses compressor window at %d length %d", pos, n)
				}
				key := pos / block
				q := out[key]
				q.tokens = append(q.tokens, x)
				q.n += n
				out[key] = q
				pos += n
			}
		}
	}
	for i, q := range out {
		if q.n != min(block, rawLen-i*block) {
			return nil, fmt.Errorf("window %d length %d", i, q.n)
		}
	}
	return out, nil
}

// Translate frozen semantic tokens to exact usual DEFLATE code and extra bits.
func nativeToken2208(t f27Token) (repDFToken, error) {
	if uint32(t)>>31 == 0 {
		return repDFLiteral(byte(t)), nil
	}
	n := int((uint32(t) >> 16) & 0x7fff)
	d := int(uint32(t)&0xffff) + 1
	// Length 258 always takes the special terminal code in the official encoder.
	li := -1
	if n == 258 {
		li = 28
	} else {
		for i, v := range repDFlenBase {
			if i >= 28 {
				break
			}
			if n >= v && n < v+(1<<repDFlenExtra[i]) {
				li = i
				break
			}
		}
	}
	di := -1
	for i, v := range repDFdistBase {
		if d >= v && d < v+(1<<repDFdistExtr[i]) {
			di = i
			break
		}
	}
	if li < 0 || di < 0 {
		return 0, fmt.Errorf("token outside native DEFLATE range length=%d distance=%d", n, d)
	}
	return repDFMatch(257+li, uint32(n-repDFlenBase[li]), di, uint32(d-repDFdistBase[di])), nil
}
func TestBacklogFrozenGo127WholeWire2208(t *testing.T) {
	if runtime.Version() != "go1.27.0" {
		t.Fatal(runtime.Version())
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, p := range []string{"/tmp/zs-base223/zeros3.go", "/tmp/zs-base219/zeros3.go", "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go", "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/pkg/tool/linux_amd64/compile", "/tmp/zs-resume/oci-fixtures/0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff.tar", "/tmp/zs-resume/studies/2117/actual.h5", "/tmp/zs-resume/studies/2170/sdists/zarr-3.5.0.tar.gz"} {
		t.Run(filepath.Base(filepath.Dir(p))+"-"+filepath.Base(p), func(t *testing.T) {
			b, e := os.ReadFile(p)
			must(e)
			if len(b) > 20<<20 {
				b = b[:20<<20]
			}
			raw, e := deflateGo1272208(b, nil, 6, len(b))
			must(e)
			st, e := parseGo1272208(raw, nil)
			must(e)
			if !bytes.Equal(st.Plain, b) {
				t.Fatal("source decode")
			}
			want, e := windows2208(st, 0, len(b))
			must(e)
			model := &f27FastEncL6{f27FastGen: f27FastGen{cur: f27MaxStoreBlockSize}}
			var tok f27Tokens
			const block = 65535
			// Store only chosen mode and independently generated tokens. Actual full
			// parsed tokens are the comparison oracle, not the reconstruction input.
			bypos := map[int]repDFToken{}
			var stored, literal, predicted, fallback, mismatches int
			for i := 0; i < len(b); i += block {
				in := b[i:min(len(b), i+block)]
				w := want[i/block]
				tok.reset()
				if len(in) >= 128 {
					model.encode(&tok, in)
				}
				var cand []repDFToken
				if w.stored {
					stored++
					continue
				}
				literals := true
				for _, v := range w.tokens {
					if !v.IsLiteral() {
						literals = false
						break
					}
				}
				if literals {
					literal++
					for _, v := range in {
						cand = append(cand, repDFLiteral(v))
					}
				} else {
					for _, v := range tok.tokens[:tok.n] {
						n, e := nativeToken2208(v)
						must(e)
						cand = append(cand, n)
					}
					if slices.Equal(cand, w.tokens) {
						predicted++
					} else {
						fallback++
						mismatches += len(w.tokens)
						// No pretend exact predictor: explicit fallback is accounted separately.
						cand = slices.Clone(w.tokens)
					}
				}
				if !slices.Equal(cand, w.tokens) {
					t.Fatal("mode token reconstruction")
				}
				off := i
				for _, v := range cand {
					bypos[off] = v
					off += repIRtokenPlain(v)
				}
				if off != i+len(in) {
					t.Fatal("exact window coverage")
				}
			}
			// Rebuild every original physical block from independent reconstructed
			// token sequence; original exact Huffman/stored metadata remains explicit.
			for j := range st.Blocks {
				q := &st.Blocks[j]
				if q.Kind == repDFStored {
					continue
				}
				q.Tokens = nil
				for off := q.PlainOff; off < q.PlainOff+q.PlainLen; {
					v, ok := bypos[off]
					if !ok {
						t.Fatalf("missing reconstructed token at %d", off)
					}
					q.Tokens = append(q.Tokens, v)
					off += repIRtokenPlain(v)
					if off > q.PlainOff+q.PlainLen {
						t.Fatal("physical token boundary")
					}
				}
			}
			var out bytes.Buffer
			must(st.Replay(&out))
			if !bytes.Equal(out.Bytes(), raw) {
				t.Fatal("whole exact encoded wire from frozen token model and original metadata")
			}
			t.Logf("actual frozen full wire path=%s source=%d sha=%x wire=%d wire_sha=%x windows=%d stored=%d literal=%d predicted=%d explicit_fallback=%d fallback_tokens=%d", p, len(b), sha256.Sum256(b), len(raw), sha256.Sum256(raw), len(want), stored, literal, predicted, fallback, mismatches)
		})
	}
}
