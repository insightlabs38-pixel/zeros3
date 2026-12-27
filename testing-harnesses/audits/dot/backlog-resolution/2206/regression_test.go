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
)

func predictBlock2206(by uint8, toks []repDFToken, storedLen int) (kind repDFBlockKind, m repIRBlockMeta, ok bool) {
	if by == repIRhZlib {
		return repIRzlibBlock(toks, storedLen)
	}
	if len(toks) > repIRpredictMax(by) && (by != repIRhGo || len(toks) > 65535) {
		return 0, m, false
	}
	var lit [286]uint32
	var dist [30]uint32
	lit[256] = 1
	for _, t := range toks {
		lit[t.Sym()]++
		if !t.IsLiteral() {
			dist[t.DistCode()]++
		}
	}
	lengths := dfhGoLengths
	if by == repIRhMiniz {
		lengths = dfhMinizLengths
	}
	nl, nd := 286, 30
	for lit[nl-1] == 0 {
		nl--
	}
	for nd > 0 && dist[nd-1] == 0 {
		nd--
	}
	if nd == 0 {
		nd = 1
		if by == repIRhGo {
			dist[0] = 1
		}
	}
	all := append(lengths(lit[:nl], 15), lengths(dist[:nd], 15)...)
	m.Kind, m.HLIT, m.HDIST = repDFDynamic, uint8(nl-257), uint8(nd-1)
	var freq [19]uint32
	put := func(sym, extra int) {
		m.CLSyms = append(m.CLSyms, repDFCLSym{Sym: uint8(sym), Extra: uint8(extra)})
		freq[sym]++
	}
	for i := 0; i < len(all); {
		v, n := all[i], 1
		for i+n < len(all) && all[i+n] == v {
			n++
		}
		i += n
		if v == 0 {
			for ; n >= 11; n -= min(n, 138) {
				put(18, min(n, 138)-11)
			}
			if n >= 3 {
				put(17, n-3)
				n = 0
			}
		} else {
			put(int(v), 0)
			for n--; n >= 3; n -= min(n, 6) {
				put(16, min(n, 6)-3)
			}
		}
		for ; n > 0; n-- {
			put(int(v), 0)
		}
	}
	copy(m.CLLens[:], lengths(freq[:], 7))
	n := 19
	for n > 4 && m.CLLens[repIRclOrder[n-1]] == 0 {
		n--
	}
	m.HCLEN = uint8(n - 4)
	return repDFDynamic, m, true
}

func deflateGo1272206(p, dict []byte, level, writeChunk int) ([]byte, error) {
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
func parseGo1272206(raw, dict []byte) (*repDFStream, error) {
	repDFinitFixed()
	s := &repDFStream{Plain: bytes.Clone(dict)}
	p := repDFparser{br: repDFbitReader{data: raw}, opt: repDFOptions{}.norm(), s: s}
	e := p.run()
	return s, e
}

func TestBacklogGo127HeaderGeometry2206(t *testing.T) {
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
			raw, e := deflateGo1272206(b, nil, 6, len(b))
			must(e)
			st, e := parseGo1272206(raw, nil)
			must(e)
			if !bytes.Equal(st.Plain, b) {
				t.Fatal("whole decode")
			}
			var replay bytes.Buffer
			must(st.Replay(&replay))
			if !bytes.Equal(replay.Bytes(), raw) {
				t.Fatal("whole exact replay")
			}
			var dyn, stored, fixed, above, maxTokens, stockGo, wideGo, newMatches, anyStock, wireHeader, storedMeta, savedMeta int
			for _, bl := range st.Blocks {
				switch bl.Kind {
				case repDFStored:
					stored++
					continue
				case repDFFixed:
					fixed++
					continue
				}
				dyn++
				maxTokens = max(maxTokens, len(bl.Tokens))
				if len(bl.Tokens) > 32767 {
					above++
				}
				original := repIRBlockMeta{Kind: bl.Kind, Final: bl.Final, HLIT: bl.HLIT, HDIST: bl.HDIST, HCLEN: bl.HCLEN, CLLens: bl.CLLens, CLSyms: bl.CLSyms, NTokens: len(bl.Tokens)}
				n := len(repIRencodeBlockMeta(nil, &original, 0))
				storedMeta += n
				wireHeader += bl.HeaderBits
				match := func(k repDFBlockKind, m repIRBlockMeta, ok bool) bool {
					return ok && k == bl.Kind && m.HLIT == bl.HLIT && m.HDIST == bl.HDIST && m.HCLEN == bl.HCLEN && m.CLLens == bl.CLLens && slices.Equal(m.CLSyms, bl.CLSyms)
				}
				old := repIRblockPredictedBy(repIRhGo, &bl)
				if old {
					stockGo++
				}
				any := old || repIRblockPredictedBy(repIRhZlib, &bl) || repIRblockPredictedBy(repIRhMiniz, &bl)
				if any {
					anyStock++
				}
				k, m, ok := predictBlock2206(repIRhGo, bl.Tokens, bl.PlainLen)
				if match(k, m, ok) {
					wideGo++
					if !old {
						newMatches++
						if !any {
							original.Pred = true
							original.PredBy = repIRhGo
							savedMeta += n - len(repIRencodeBlockMeta(nil, &original, 0))
						}
					}
				}
			}
			t.Logf("actual Go1.27 header source=%s bytes=%d sha=%x raw=%d dyn=%d fixed=%d stored=%d >32767=%d max_tokens=%d old_go_exact=%d wide_go_exact=%d old_any_exact=%d newly_go=%d dynamic_header_bits=%d explicit_meta=%d potential_added_meta_savings=%d", p, len(b), sha256.Sum256(b), len(raw), dyn, fixed, stored, above, maxTokens, stockGo, wideGo, anyStock, newMatches, wireHeader, storedMeta, savedMeta)
		})
	}
}
