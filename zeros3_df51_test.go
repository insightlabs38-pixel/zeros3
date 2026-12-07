package main

import (
	"bytes"
	"crypto/sha256"
	"slices"
	"testing"
)

// df51Encode codes data as a cold record with dictionary d (nil: none).
func df51Encode(t *testing.T, d *packDict, data []byte) []byte {
	t.Helper()
	c := newBlockCompressor(true, nativeBlockLog)
	c.native, c.blk = true, d
	out, ok := c.encodeNative(data)
	if !ok {
		return nil
	}
	return slices.Clone(out)
}

// TestDF51TrialReuseExact: the winning dictionary carries the probe's block
// codings, and a cold record coded with them is byte-identical to one coded
// afresh (an LZRC block is a function of the dictionary, its model, the block
// and its limit), for small and multi-block records alike; a different block
// size takes nothing from them; every record decodes exactly.
func TestDF51TrialReuseExact(t *testing.T) {
	for _, objs := range [][][]byte{df33Values(df33SmallObjects(300)), df33Values(df33BigObjects(200)), func() (o [][]byte) {
		for i := range 40 {
			o = append(o, append(b5Text(uint64(900+i%5), 70<<10), genRandomBytes(int64(i), 9<<10)...))
		}
		return
	}()} {
		b, read := df33Batch(objs)
		d := selectNativeDict(b, read, nativeDictMaxBytes)
		if d == nil {
			t.Fatal("no dictionary")
		}
		if len(d.trial) == 0 || d.trialLog != nativeBlockLog {
			t.Fatalf("winner holds no probe codings (%d)", len(d.trial))
		}
		fresh := &packDict{sha: d.sha, copySHA: d.copySHA, data: d.data, stream: d.stream, model: d.model}
		hits := 0
		for _, o := range objs {
			bs := 1 << nativeBlockLog
			if _, ok := d.trial[sha256.Sum256(o[:min(len(o), bs)])]; ok {
				hits++
			}
			a, f := df51Encode(t, d, o), df51Encode(t, fresh, o)
			if !bytes.Equal(a, f) {
				t.Fatalf("record of %d bytes: reused coding differs from a fresh one", len(o))
			}
			if a == nil {
				continue
			}
			dv := func([32]byte) (packDictValue, error) { return packDictValue{data: d.data, model: d.model}, nil }
			got, err := decodePackPayloadD(packCodecNative, a, uint32(len(o)), sha256.Sum256(o), nil, dv, true)
			if err != nil || !bytes.Equal(got, o) {
				t.Fatalf("decode: %v", err)
			}
		}
		if hits == 0 {
			t.Fatal("no record's first block was probed")
		}
		// another block size: the codings are not used (equal to fresh coding at that size)
		c1 := newBlockCompressor(true, nativeBlockLog-1)
		c1.native, c1.blk = true, d
		c2 := newBlockCompressor(true, nativeBlockLog-1)
		c2.native, c2.blk = true, fresh
		for _, o := range objs[:10] {
			x, _ := c1.encodeNative(o)
			x = slices.Clone(x)
			y, _ := c2.encodeNative(o)
			if !bytes.Equal(x, y) {
				t.Fatal("codings reused across block sizes")
			}
		}
	}
}

// TestDF51SharedCover: with holders > 0 every dictionary byte lies in a
// ctxCoverWindow-byte window, wholly inside one run, that at least holders
// sample records contain (checked by substring search); runs start at the
// returned cuts; holders 0 is DF33's selection.
func TestDF51SharedCover(t *testing.T) {
	recs := df33Values(df33BigObjects(300))
	plain, cuts0 := coverPackDictShared(recs, 64<<10, 0)
	if cuts0 != nil || !bytes.Equal(plain, coverPackDict(recs, 64<<10)) {
		t.Fatal("holders 0 is not DF33's selection")
	}
	for _, h := range []int{2, 4} {
		dict, cuts := coverPackDictShared(recs, 64<<10, h)
		if len(dict) < 1<<10 || len(cuts) == 0 || cuts[0] != 0 || !slices.IsSorted(cuts) {
			t.Fatalf("holders %d: %d bytes, cuts %v", h, len(dict), cuts[:min(3, len(cuts))])
		}
		ends := append(cuts[1:len(cuts):len(cuts)], len(dict))
		holds := func(w []byte) int {
			n := 0
			for _, r := range recs {
				if bytes.Contains(r, w) {
					n++
				}
			}
			return n
		}
		for r, a := range cuts {
			run := dict[a:ends[r]]
			covered := make([]bool, len(run))
			for i := 0; i+ctxCoverWindow <= len(run); i++ {
				if holds(run[i:i+ctxCoverWindow]) >= h {
					for j := i; j < i+ctxCoverWindow; j++ {
						covered[j] = true
					}
				}
			}
			if i := slices.Index(covered, false); i >= 0 {
				t.Fatalf("holders %d: run %d byte %d is in no window %d records hold", h, r, i, h)
			}
		}
	}
	// unshared records: nothing qualifies
	var rnd [][]byte
	for i := range 20 {
		rnd = append(rnd, b5Text(uint64(7000+i), 8<<10))
	}
	if d, _ := coverPackDictShared(rnd, 32<<10, 4); len(d) > 0 && len(d) < 1<<10 {
		t.Fatalf("a dictionary under 1 KiB: %d", len(d))
	}
}
