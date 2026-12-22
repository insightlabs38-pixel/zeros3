package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"io"
	"math/rand/v2"
	"sync"
	"testing"
)

// df44Text builds compressible text records over a shared vocabulary.
func df44Text(rng *rand.Rand, n int) []byte {
	words := []string{"package", "func", "return", "error", "nil", "struct", "\n\t", "if err != nil {", "}\n", "string", "int64", "bytes", "// comment", "zeros3", "store", "pack", "\"key\": ", "{\"name\": \"", "\"version\": \"1.", ", "}
	var b []byte
	for len(b) < n {
		if rng.IntN(9) == 0 {
			b = append(b, byte(rng.IntN(256)))
			continue
		}
		b = append(b, words[rng.IntN(len(words))]...)
	}
	return b[:n]
}

func df44Inflate(t testing.TB, z, dict []byte, n int) []byte {
	t.Helper()
	got := make([]byte, n)
	if err := inflateExact(got, z, dict); err != nil {
		t.Fatalf("engine inflate: %v", err)
	}
	std, err := io.ReadAll(flate.NewReaderDict(bytes.NewReader(z), dict))
	if err != nil || !bytes.Equal(std, got) {
		t.Fatalf("compress/flate disagrees: %v", err)
	}
	return got
}

// The prepared-context encoder writes valid DEFLATE that both inflaters decode to
// the record, with and without a context, for every record shape and context size.
func TestDF44PreparedDeflateRoundtrip(t *testing.T) {
	rng := rand.New(rand.NewPCG(44, 1))
	e := &pdEncoder{}
	for it := range 1500 {
		var dict []byte
		switch it % 4 {
		case 1:
			dict = df44Text(rng, 1+rng.IntN(16<<10))
		case 2:
			dict = df44Text(rng, 33<<10+rng.IntN(8<<10)) // longer than the window
		case 3:
			dict = make([]byte, rng.IntN(64))
		}
		var rec []byte
		switch rng.IntN(5) {
		case 0:
			rec = make([]byte, 1+rng.IntN(packPresetMaxRecord))
			for i := range rec {
				rec[i] = byte(rng.IntN(256))
			}
		case 1:
			rec = bytes.Repeat([]byte{byte(rng.IntN(256))}, 1+rng.IntN(5000))
		case 2:
			if len(dict) > 0 {
				j := rng.IntN(len(dict))
				rec = append(rec, dict[j:min(len(dict), j+1+rng.IntN(600))]...)
				rec = append(rec, dict[:min(len(dict), rng.IntN(300))]...) // farthest reach
			}
			rec = append(rec, df44Text(rng, 1+rng.IntN(800))...)
		default:
			rec = df44Text(rng, 1+rng.IntN(70<<10)) // long records exercise the distance limit
		}
		var ctx *pdContext
		if dict != nil {
			ctx = newPDContext(dict)
		}
		out, ok := e.Encode([]byte("hdr"), ctx, rec, 1<<20)
		if !ok || string(out[:3]) != "hdr" {
			t.Fatalf("iteration %d: encode failed", it)
		}
		if got := df44Inflate(t, out[3:], dict, len(rec)); !bytes.Equal(got, rec) {
			t.Fatalf("iteration %d: roundtrip mismatch", it)
		}
		for _, tok := range e.toks {
			if tok&pdMatchFlag != 0 && int(tok&0xffff)+1 > pdMaxDist {
				t.Fatalf("distance %d beyond the window", tok&0xffff+1)
			}
		}
		// The limit is exact: one byte less than the output fails, the size itself passes.
		n := len(out) - 3
		if _, ok := e.Encode(nil, ctx, rec, n-1); ok {
			t.Fatalf("iteration %d: %d bytes accepted under limit %d", it, n, n-1)
		}
		if again, ok := e.Encode(nil, ctx, rec, n); !ok || !bytes.Equal(again, out[3:]) {
			t.Fatalf("iteration %d: encoding is not deterministic at its own size", it)
		}
	}
}

// Code lengths are complete (Kraft sum exactly one), within the limit, and give
// every used symbol a code, including degenerate and skewed distributions.
func TestDF44HuffmanLengthsComplete(t *testing.T) {
	rng := rand.New(rand.NewPCG(44, 2))
	var s pdHuffScratch
	check := func(freq []int32, limit int) {
		lens := make([]uint8, len(freq))
		pdHuffLens(freq, limit, lens, &s)
		used, kraft := 0, 0.0
		for i, l := range lens {
			if freq[i] > 0 && l == 0 {
				t.Fatalf("used symbol %d has no code", i)
			}
			if int(l) > limit {
				t.Fatalf("length %d over limit %d", l, limit)
			}
			if l > 0 {
				used++
				kraft += 1 / float64(int(1)<<l)
			}
		}
		if used > 0 && kraft != 1 {
			t.Fatalf("Kraft sum %v for %v", kraft, freq)
		}
		if !repDFValidLengths(lens, true) {
			t.Fatalf("lengths rejected by the replay validator: %v", lens)
		}
	}
	for it := range 3000 {
		n, limit := 2+rng.IntN(285), 15
		if it%3 == 0 {
			n, limit = 19, 7
		}
		freq := make([]int32, n)
		switch it % 4 {
		case 0: // Fibonacci frequencies force the limit
			a, b := int32(1), int32(1)
			for i := range freq {
				freq[i] = a
				a, b = b, min(a+b, 1<<30)
			}
		case 1:
			freq[rng.IntN(n)] = int32(1 + rng.IntN(100))
		default:
			for i := range freq {
				if rng.IntN(3) > 0 {
					freq[i] = int32(rng.IntN(1000))
				}
			}
		}
		check(freq, limit)
	}
}

// A pack's preset context is prepared once and shared; preset and independent
// records decode through the pack decoder, and packPriceLen is the exact length
// the hot compressor stores for a small record.
func TestDF44PackCompressorPreparedContext(t *testing.T) {
	rng := rand.New(rand.NewPCG(44, 3))
	dict := df44Text(rng, 16<<10)
	d := &packDict{sha: sha256.Sum256(dict), data: dict}
	var wg sync.WaitGroup
	ctxs := make([]*pdContext, 8)
	for i := range ctxs {
		wg.Add(1)
		go func() { defer wg.Done(); ctxs[i] = d.deflateContext() }()
	}
	wg.Wait()
	for _, c := range ctxs {
		if c != ctxs[0] || c == nil {
			t.Fatal("the prepared context is not shared")
		}
	}
	comp := newPackCompressor()
	comp.blk, comp.preset = d, true
	dictFn := func([32]byte) (packDictValue, error) { return packDictValue{data: dict}, nil }
	presets := 0
	for range 400 {
		rec := df44Text(rng, 1+rng.IntN(packPresetMaxRecord))
		indep, icodec := comp.encodeIndependent(rec)
		if want := packDeflateLen(rec); int64(len(indep)) != want {
			t.Fatalf("packPriceLen %d, stored %d", want, len(indep))
		}
		indep = bytes.Clone(indep)
		payload, codec := comp.encode(rec)
		if codec == packCodecPreset {
			presets++
			if len(payload) >= len(indep) {
				t.Fatalf("preset %d does not beat independent %d", len(payload), len(indep))
			}
		} else if codec != icodec || !bytes.Equal(payload, indep) {
			t.Fatalf("non-preset record differs from its independent coding")
		}
		got, err := decodePackPayloadD(codec, payload, uint32(len(rec)), sha256.Sum256(rec), nil, dictFn, true)
		if err != nil || !bytes.Equal(got, rec) {
			t.Fatalf("pack decode (codec %d): %v", codec, err)
		}
	}
	// Records near the 1/16 rule: the price is the stored length on both sides of it.
	for range 600 {
		n := 64 + rng.IntN(packPresetMaxRecord-64)
		rec := df44Text(rng, n)
		for i := rng.IntN(n/3 + 1); i < n; i++ {
			rec[i] = byte(rng.Uint32())
		}
		stored, _ := comp.encodeIndependent(rec)
		if want := packDeflateLen(rec); int64(len(stored)) != want {
			t.Fatalf("near the rule: packPriceLen %d, stored %d of %d", want, len(stored), n)
		}
	}
	if presets < 100 {
		t.Fatalf("only %d of 400 records used the context", presets)
	}
}

// Records whose only distance code is 0, 1 or a far code still get a complete distance code.
func TestDF44SingleDistanceCode(t *testing.T) {
	e := &pdEncoder{}
	for _, rec := range [][]byte{
		bytes.Repeat([]byte("a"), 300),  // distance 1 (code 0)
		bytes.Repeat([]byte("ab"), 150), // distance 2 (code 1)
		append(append(df44Text(rand.New(rand.NewPCG(9, 9)), 200), make([]byte, 9000)...), []byte("package func return error")...),
	} {
		out, ok := e.Encode(nil, nil, rec, 1<<20)
		if !ok {
			t.Fatal("encode failed")
		}
		if got := df44Inflate(t, out, nil, len(rec)); !bytes.Equal(got, rec) {
			t.Fatal("roundtrip mismatch")
		}
	}
}

// df44FlateSmallRecords selects the pre-DF44 small-record coder for one test. Fixtures sized so
// that a translation or compact basis pays against compress/flate prices keep their premise; the
// native coder stores those raw blocks more cheaply, and TestDF44TranslationAtNativePrices checks
// that the engine then keeps them raw.
func df44FlateSmallRecords(t *testing.T) {
	pdSmallRecords = false
	t.Cleanup(func() { pdSmallRecords = true })
}

// At native small-record prices the GF7 fixture's blocks are cheaper stored raw than translated:
// the compiler plans no block, and the published representation still reads back exactly.
func TestDF44TranslationAtNativePrices(t *testing.T) {
	g1CDCSpecific(t, "cdcref") // as TestGF7TranslatedAuthority: named CDC chunk ids of another object
	raw := gf2TarFixture(t, false)
	one := gf2GzipFixture(t, raw, 1, 65<<10, "source.tar")
	two := gf2GzipFixture(t, raw, 9, 83<<10, "different.tar")
	l := newAuthLab(t)
	l.put("base", one)
	l.put("target", two)
	mustOK(t, l.s.ensureFeature(agFeature))
	stats := gf7Publish(t, l, one, two, l.man("base"), l.man("target"))
	if stats.PlannedBlocks != 0 {
		t.Fatalf("%d blocks translated although raw blocks price lower", stats.PlannedBlocks)
	}
	l.exact("native-priced translation")
	l.verifyOK("native-priced translation")
}

func FuzzDF44PreparedDeflate(f *testing.F) {
	f.Add([]byte("abcabcabc"), []byte("abcabcabcxyz"))
	f.Add([]byte{}, bytes.Repeat([]byte{0}, 300))
	f.Add(bytes.Repeat([]byte("0123456789"), 4000), []byte("0123456789 tail"))
	f.Fuzz(func(t *testing.T, dict, rec []byte) {
		if len(rec) == 0 || len(rec) > 1<<16 || len(dict) > 1<<16 {
			return
		}
		var ctx *pdContext
		if len(dict) > 0 {
			ctx = newPDContext(dict)
		}
		e := &pdEncoder{}
		out, ok := e.Encode(nil, ctx, rec, len(rec)+64)
		if !ok {
			return // the limit is the caller's; raw is always correct
		}
		if got := df44Inflate(t, out, dict, len(rec)); !bytes.Equal(got, rec) {
			t.Fatal("roundtrip mismatch")
		}
	})
}
