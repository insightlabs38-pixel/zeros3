package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash/crc32"
	"testing"
)

// DF174: exact DEFLATE matchers.

func df174Plain(n int) []byte {
	x := uint64(174)
	rnd := func(k int) int { x = x*6364136223846793005 + 1442695040888963407; return int((x >> 33) % uint64(k)) }
	var words [600][]byte
	for i := range words {
		w := make([]byte, 2+rnd(9))
		for j := range w {
			w[j] = "etaoinshrdlucmfwypvbgkjqxz_ .(){}"[min(rnd(33), rnd(33))]
		}
		words[i] = w
	}
	var out []byte
	for len(out) < n {
		switch k := rnd(100); {
		case k < 60:
			for range 1 + rnd(40) {
				out = append(append(out, words[min(rnd(600), rnd(600))]...), ' ')
			}
		case k < 75: // an earlier stretch again, a little changed
			if len(out) > 100 {
				from, l := len(out)-1-rnd(min(len(out)-1, 60000)), 20+rnd(900)
				for i := range l {
					c := out[from+i]
					if rnd(200) == 0 {
						c++
					}
					out = append(out, c)
				}
			}
		case k < 88: // machine words
			for range 1 + rnd(200) {
				out = append(out, byte(rnd(4)*16), 0x48, byte(0x80+rnd(12)), byte(rnd(256)), 0, 0)
			}
		case k < 94:
			c := byte(rnd(3))
			for range rnd(1500) {
				out = append(out, c)
			}
		default:
			for range rnd(600) {
				out = append(out, byte(rnd(256)))
			}
		}
	}
	return out[:n]
}

// df174Golden are the raw streams of df174Plain(400000) by real compressors, as SHA-256 prefixes: zlib 1.3 (CPython),
// Node.js 22 (Chromium zlib), Go 1.25 compress/flate and miniz_oxide 0.9.1 (flate2); DF174/code/golden.sh made them.
var df174Golden = []struct {
	family byte
	level  uint8
	sha    string
}{
	{dfxZlib, 4, "00358dbced58e71170ed95347cdc7843"},
	{dfxZlib, 5, "a56968bcb058bb4c55b79dc9b25fcc3b"},
	{dfxZlib, 6, "f13394d6a1048115dcc1f52a7d094d7f"},
	{dfxZlib, 7, "f359900c44a71f7a494071b9f479089e"},
	{dfxZlib, 8, "9b764c1545f6fd59cc890319a223955b"},
	{dfxZlib, 9, "4b71c680c3c3dfc8594a4cc60f7bac19"},
	{dfxChromium, 4, "82af98ec76a2dfd20a10fef84040f773"},
	{dfxChromium, 5, "dac0e239d99ec30c31a7ceb17e97f01c"},
	{dfxChromium, 6, "d26f54a366ed3f43be484ea47295530e"},
	{dfxChromium, 7, "02005f6af69710f41cfd195ab700cc64"},
	{dfxChromium, 8, "8e4d7dae2b065d5ca575c01ee755aa4c"},
	{dfxChromium, 9, "fe783cbf642dad070d762ed855364fa8"},
	{dfxGo, 4, "63de4b1c85ceb231bf653385ae3f9641"},
	{dfxGo, 5, "555fcf8f29065b099b9c13a734a1b270"},
	{dfxGo, 6, "015f2fa4336c3167cf297c9fd0ca5e7e"},
	{dfxGo, 7, "4a371cefc72f280f443e054c92d7649d"},
	{dfxGo, 8, "9eada36f42a95ad854930e7e7b8cc13d"},
	{dfxGo, 9, "20c839fe930d9aaada30a9bdc360bffc"},
	{dfxMiniz, 2, "1c8a47664201ab74332bc12e5324b75e"},
	{dfxMiniz, 3, "d1abf81c30e89bc00774f5e25d000617"},
	{dfxMiniz, 4, "191d8912d4a155e42846d953064cbe98"},
	{dfxMiniz, 5, "441f5dc7def3c12be0246c6b29bfb23f"},
	{dfxMiniz, 6, "1331a610f1ec6732aef31a87e7c3651d"},
	{dfxMiniz, 7, "3547c5944effa662ebc5040e4c2675d7"},
	{dfxMiniz, 8, "99d3e38152169fabe755b8c672a2df57"},
	{dfxMiniz, 9, "f7e6d014b1d9ea12b44916379910b32b"},
	{dfxMiniz, 10, "dfd7140f5e9687069885dd281a1db6cd"},
}

// df174Deflate is the raw stream compressor family writes for p: its matcher's tokens in its blocks under its headers.
func df174Deflate(t testing.TB, family byte, level uint8, p []byte) []byte {
	t.Helper()
	var carry repIRcarry
	runs, err := dfxDecode([]byte{byte(repIRExact), family*32 + level, 0}, p, 0, 0, &carry)
	mustOK(t, err)
	carry.release()
	var toks []repDFToken
	pos := 0
	for _, r := range runs {
		for range r.Lits {
			toks = append(toks, repDFLiteral(p[pos]))
			pos++
		}
		if r.M != 0 {
			toks = append(toks, r.M)
			pos += r.M.Length()
		}
	}
	var out bytes.Buffer
	w := repDFNewStreamWriter(&out)
	by := []uint8{repIRhZlib, repIRhZlib, repIRhGo, repIRhMiniz}[family]
	block := func(toks []repDFToken, n int, final bool) {
		kind, m, ok := repIRpredictBlock(by, toks, n)
		if len(toks) == 0 { // Go ends with an empty block when the last one was full
			kind, m, ok = repDFFixed, repIRBlockMeta{}, true
		}
		if !ok {
			t.Fatalf("no header for %d tokens", len(toks))
		}
		b := &repDFBlock{Final: final, Kind: kind, HLIT: m.HLIT, HDIST: m.HDIST, HCLEN: m.HCLEN, CLLens: m.CLLens, CLSyms: m.CLSyms}
		if kind == repDFDynamic {
			b.LitLens, b.DistLens = repIRExpandLengths(&m)
		}
		mustOK(t, w.Begin(b))
		for _, x := range toks {
			mustOK(t, w.Token(x))
		}
		mustOK(t, w.End())
	}
	from, n, codes := 0, 0, 1
	flags := 0
	for i, x := range toks {
		n += repIRtokenPlain(x)
		cut := false
		switch family {
		case dfxMiniz: // 64 KiB of LZ codes, or 31 KiB of plaintext that does not shrink
			if codes++; !x.IsLiteral() {
				codes += 2
			}
			if flags++; flags == 8 {
				codes, flags = codes+1, 0
			}
			cut = codes > 64<<10-8 || n > 31<<10 && codes*115>>7 >= n
		case dfxGo:
			cut = i+1-from == 1<<14
		default:
			cut = i+1-from == 1<<14-1
		}
		if cut && (family == dfxGo || i+1 < len(toks)) {
			block(toks[from:i+1], n, false)
			from, n, codes, flags = i+1, 0, 1, 0
		}
	}
	if family == dfxGo { // Close writes an empty final stored block
		if from < len(toks) {
			block(toks[from:], n, false)
		}
		b := &repDFBlock{Final: true, Kind: repDFStored, AutoPad: true}
		mustOK(t, w.Begin(b))
		mustOK(t, w.Stored(b, nil))
	} else {
		block(toks[from:], n, true)
	}
	mustOK(t, w.Finish(0, uint8((8-w.BitPos()%8)%8)))
	return out.Bytes()
}

func df174Gzip(raw, p []byte) []byte {
	out := append([]byte{0x1f, 0x8b, 8, 0, 0, 0, 0, 0, 0, 0xff}, raw...)
	c, n := crc32.ChecksumIEEE(p), uint32(len(p))
	return append(out, byte(c), byte(c>>8), byte(c>>16), byte(c>>24), byte(n), byte(n>>8), byte(n>>16), byte(n>>24))
}

func TestDF174GoldenCompressors(t *testing.T) {
	p := df174Plain(400000)
	for _, g := range df174Golden {
		t.Run(fmt.Sprintf("%d.%d", g.family, g.level), func(t *testing.T) {
			raw := df174Deflate(t, g.family, g.level, p)
			if sum := sha256.Sum256(raw); hex.EncodeToString(sum[:16]) != g.sha {
				t.Fatalf("stream of %d bytes is not the compressor's", len(raw))
			}
		})
	}
}
