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

// TestDF51StagedTrials: staged trials are deterministic and, where they choose
// another dictionary than full trials on DF33's fixtures (small structured
// objects, large shared templates, mixed compressible and random records), the
// batch's actual stored size under their choice (records plus both dictionary
// copies) is within 1% of full trials' choice; the winner's reused codings
// cover probe blocks.
func TestDF51StagedTrials(t *testing.T) {
	defer func(v bool) { nativeDictStaged = v }(nativeDictStaged)
	mixed := func() (o [][]byte) {
		for i := range 48 {
			o = append(o, append(b5Text(uint64(900+i%5), 70<<10), genRandomBytes(int64(i), 9<<10)...))
		}
		return
	}()
	stored := func(d *packDict, objs [][]byte) (n int64) {
		for _, r := range objs {
			if p := df51Encode(t, d, r); p != nil {
				n += int64(len(p))
			} else {
				n += int64(len(r))
			}
		}
		if d != nil {
			n += 2 * int64(len(d.stream))
		}
		return n
	}
	for fx, objs := range [][][]byte{df33Values(df33SmallObjects(400)), df33Values(df33BigObjects(300)), mixed} {
		b, read := df33Batch(objs)
		nativeDictStaged = false
		full := selectNativeDict(b, read, nativeDictMaxBytes)
		nativeDictStaged = true
		a, c := selectNativeDict(b, read, nativeDictMaxBytes), selectNativeDict(b, read, nativeDictMaxBytes)
		if (a == nil) != (c == nil) || a != nil && a.sha != c.sha {
			t.Fatalf("fixture %d: staged trials are not deterministic", fx)
		}
		if (full == nil) != (a == nil) || full != nil && full.sha != a.sha {
			if sf, sa := stored(full, objs), stored(a, objs); 100*sa > 101*sf {
				t.Fatalf("fixture %d: staged choice stores %d bytes, full trials' %d", fx, sa, sf)
			}
		}
		if a == nil {
			t.Fatalf("fixture %d: no dictionary", fx)
		}
		if len(a.trial) == 0 {
			t.Fatalf("fixture %d: reused codings: %d entries", fx, len(a.trial))
		}
	}
}
