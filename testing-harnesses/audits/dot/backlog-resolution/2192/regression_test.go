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
	"time"
)

func deflateGo1272192(p, dict []byte, level, writeChunk int) ([]byte, error) {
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
func parseGo1272192(raw, dict []byte) (*repDFStream, error) {
	repDFinitFixed()
	s := &repDFStream{Plain: bytes.Clone(dict)}
	p := repDFparser{br: repDFbitReader{data: raw}, opt: repDFOptions{}.norm(), s: s}
	e := p.run()
	return s, e
}

// The Huffman writer may combine multiple compressor windows under one DEFLATE
// block header. Slice decoded token decisions by actual 65535-byte compressor
// position, not by bitstream block header.
type goWindow2192 struct {
	tokens []repDFToken
	stored bool
	n      int
}

func windows2192(st *repDFStream, prefix, rawLen int) (map[int]goWindow2192, error) {
	const block = 65535
	out := map[int]goWindow2192{}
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
func TestBacklogGo127ExhaustiveRestart2192(t *testing.T) {
	if !bytes.HasPrefix([]byte(runtime.Version()), []byte("go1.27")) {
		t.Fatal("must run official Go1.27")
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	corpora := []string{"/tmp/zs-base223/zeros3.go", "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go", "/tmp/zs-resume/oci-fixtures/0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff.tar", "/tmp/zs-resume/studies/2117/actual.h5", "/tmp/zs-resume/studies/2170/sdists/zarr-3.5.0.tar.gz", "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/pkg/tool/linux_amd64/compile", "/tmp/zs-base219/zeros3.go"}
	for _, path := range corpora {
		t.Run(filepath.Base(path), func(t *testing.T) {
			src, e := os.ReadFile(path)
			must(e)
			if len(src) > 20<<20 {
				src = src[:20<<20]
			}
			raw, e := deflateGo1272192(src, nil, 6, len(src))
			must(e)
			alt, e := deflateGo1272192(src, nil, flate.DefaultCompression, 8191)
			must(e)
			if !bytes.Equal(raw, alt) {
				t.Fatal("default/explicit write segmentation differs")
			}
			st, e := parseGo1272192(raw, nil)
			must(e)
			if !bytes.Equal(src, st.Plain) {
				t.Fatal("native complete decode")
			}
			var replay bytes.Buffer
			must(st.Replay(&replay))
			if !bytes.Equal(replay.Bytes(), raw) {
				t.Fatal("native exact raw stream replay")
			}
			const block = 65535
			parts, e := windows2192(st, 0, len(src))
			must(e)
			type tally struct {
				total, exactBlock, exactToken, stored, badBoundary int
				tokens, matchEqual                                 int64
			}
			stats := map[int]*tally{}
			for _, k := range []int{1, 2, 4} {
				stats[k] = &tally{}
			}
			start := time.Now()
			elapsed := map[int]time.Duration{}
			primeBytes := map[int]int64{}
			for i := 1; i < len(parts); i++ {
				target := parts[i]
				lo, hi := i*block, i*block+target.n
				for _, k := range []int{1, 2, 4} {
					r := stats[k]
					r.total++
					beg := lo
					var dict []byte
					if k == -1 {
						dict = src[max(0, lo-32768):lo]
					} else {
						beg = max(0, lo-k*block)
					}
					t0 := time.Now()
					enc, e := deflateGo1272192(src[beg:hi], dict, 6, hi-beg)
					elapsed[k] += time.Since(t0)
					primeBytes[k] += int64(lo - beg)
					must(e)
					parsed, e := parseGo1272192(enc, dict)
					must(e)
					if !bytes.Equal(parsed.Plain[len(dict):], src[beg:hi]) {
						t.Fatal("restarted exact decode")
					}
					windows, e := windows2192(parsed, len(dict), hi-beg)
					must(e)
					cand, ok := windows[(lo-beg)/block]
					if !ok || cand.n != target.n {
						r.badBoundary++
						continue
					}
					if cand.stored == target.stored && slices.Equal(cand.tokens, target.tokens) {
						r.exactBlock++
					} else if k >= 2 {
						t.Logf("actual divergent prime=%d block=%d stored=%v/%v tokens=%d/%d", k, i, target.stored, cand.stored, len(target.tokens), len(cand.tokens))
					}
					if target.stored {
						r.stored++
						continue
					}
					if slices.Equal(cand.tokens, target.tokens) {
						r.exactToken++
					}
					// Exact positional token agreement, not edit distance or recipe size.
					pos := 0
					byPos := map[int]repDFToken{}
					for _, x := range cand.tokens {
						byPos[pos] = x
						pos += repIRtokenPlain(x)
					}
					pos = 0
					for _, x := range target.tokens {
						r.tokens++
						if y, ok := byPos[pos]; ok && y == x {
							r.matchEqual++
						}
						pos += repIRtokenPlain(x)
					}
				}
			}
			t.Logf("actual Go1.27 version=%s body=%d SHA=%x raw=%d SHA=%x blocks=%d elapsed=%v", runtime.Version(), len(src), sha256.Sum256(src), len(raw), sha256.Sum256(raw), len(parts), time.Since(start))
			for _, k := range []int{1, 2, 4} {
				r := stats[k]
				t.Logf("actual restart prime-blocks=%d tested=%d same-window-decisions=%d same-nonstored-tokens=%d stored=%d bad-boundary=%d positional=%d/%d primed_bytes=%d compressed_time=%v", k, r.total, r.exactBlock, r.exactToken, r.stored, r.badBoundary, r.matchEqual, r.tokens, primeBytes[k], elapsed[k])
			}
		})
	}
}
