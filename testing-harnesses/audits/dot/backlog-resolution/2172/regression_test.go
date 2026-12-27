package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func deflateGo1272172(p, dict []byte, level, writeChunk int) ([]byte, error) {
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
func parseGo1272172(raw, dict []byte) (*repDFStream, error) {
	repDFinitFixed()
	s := &repDFStream{Plain: bytes.Clone(dict)}
	p := repDFparser{br: repDFbitReader{data: raw}, opt: repDFOptions{}.norm(), s: s}
	e := p.run()
	return s, e
}
func TestBacklogGo127FastBlockRestart2172(t *testing.T) {
	if !bytes.HasPrefix([]byte(runtime.Version()), []byte("go1.27")) {
		t.Fatal("must run official Go1.27")
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	corpora := []string{"/tmp/zs-base223/zeros3.go", "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go", "/tmp/zs-resume/oci-fixtures/0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff.tar", "/tmp/zs-resume/studies/2117/actual.h5", "/tmp/zs-resume/studies/2170/sdists/zarr-3.5.0.tar.gz"}
	for _, path := range corpora {
		t.Run(filepath.Base(path), func(t *testing.T) {
			src, e := os.ReadFile(path)
			must(e)
			if len(src) > 4<<20 {
				src = src[:4<<20]
			}
			raw, e := deflateGo1272172(src, nil, 6, len(src))
			must(e)
			alt, e := deflateGo1272172(src, nil, flate.DefaultCompression, 8191)
			must(e)
			if !bytes.Equal(raw, alt) {
				t.Fatal("default/explicit write segmentation differs")
			}
			st, e := parseGo1272172(raw, nil)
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
			parts := map[int]repDFBlock{}
			for _, b := range st.Blocks {
				if b.PlainLen == 0 {
					continue
				}
				if b.PlainOff%block != 0 || b.PlainLen != min(block, len(src)-b.PlainOff) {
					t.Fatal("Go1.27 block geometry", b)
				}
				parts[b.PlainOff/block] = b
			}
			type tally struct {
				total, exactBlock, exactToken, stored, badBoundary int
				tokens, matchEqual                                 int64
			}
			stats := map[int]*tally{}
			for _, k := range []int{-1, 0, 1, 2, 4} {
				stats[k] = &tally{}
			}
			start := time.Now()
			for i := 1; i < len(parts); i += max(1, len(parts)/18) {
				target := parts[i]
				lo, hi := target.PlainOff, target.PlainOff+target.PlainLen
				for _, k := range []int{-1, 0, 1, 2, 4} {
					r := stats[k]
					r.total++
					beg := lo
					var dict []byte
					if k == -1 {
						dict = src[max(0, lo-32768):lo]
					} else {
						beg = max(0, lo-k*block)
					}
					enc, e := deflateGo1272172(src[beg:hi], dict, 6, hi-beg)
					must(e)
					parsed, e := parseGo1272172(enc, dict)
					must(e)
					if !bytes.Equal(parsed.Plain[len(dict):], src[beg:hi]) {
						t.Fatal("restarted exact decode")
					}
					var cand *repDFBlock
					for j := range parsed.Blocks {
						b := &parsed.Blocks[j]
						if b.PlainOff == len(dict)+lo-beg && b.PlainLen == target.PlainLen {
							cand = b
							break
						}
					}
					if cand == nil {
						r.badBoundary++
						continue
					}
					if cand.Kind == target.Kind && slices.Equal(cand.Tokens, target.Tokens) {
						r.exactBlock++
					}
					if target.Kind == repDFStored {
						r.stored++
						continue
					}
					if slices.Equal(cand.Tokens, target.Tokens) {
						r.exactToken++
					}
					// Exact positional token agreement, not edit distance or recipe size.
					pos := 0
					byPos := map[int]repDFToken{}
					for _, x := range cand.Tokens {
						byPos[pos] = x
						pos += repIRtokenPlain(x)
					}
					pos = 0
					for _, x := range target.Tokens {
						r.tokens++
						if y, ok := byPos[pos]; ok && y == x {
							r.matchEqual++
						}
						pos += repIRtokenPlain(x)
					}
				}
			}
			t.Logf("actual Go1.27 version=%s body=%d SHA=%x raw=%d SHA=%x blocks=%d elapsed=%v", runtime.Version(), len(src), sha256.Sum256(src), len(raw), sha256.Sum256(raw), len(parts), time.Since(start))
			for _, k := range []int{-1, 0, 1, 2, 4} {
				r := stats[k]
				t.Logf("actual restart prime-blocks=%d tested=%d same-basic-block=%d same-nonstored-tokens=%d stored=%d bad-boundary=%d positional=%d/%d", k, r.total, r.exactBlock, r.exactToken, r.stored, r.badBoundary, r.matchEqual, r.tokens)
			}
		})
	}
}
