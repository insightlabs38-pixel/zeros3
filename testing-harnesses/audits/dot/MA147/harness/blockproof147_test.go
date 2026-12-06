package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"testing"
)

func blockedProof147(stored []byte, logical uint32, sum [32]byte, dst *[]byte, lookup packDictFunc, rawAlias bool) error {
	codec := byte(packCodecBlocked)
	if e := checkPackLengths(codec, uint32(len(stored)), logical); e != nil {
		return fmt.Errorf("chunk %x: %w", sum, e)
	}
	b, e := parsePackBlocksCodec(codec, stored, len(stored), logical)
	if e != nil {
		return fmt.Errorf("chunk %x: %w", sum, e)
	}
	d, e := b.dictBytes(lookup)
	if e != nil {
		return fmt.Errorf("chunk %x: %w", sum, e)
	}
	h := sha256.New()
	for i := range b.lens {
		lo, hi := b.blockSpan(i, logical)
		p := stored[b.offs[i] : b.offs[i]+int(b.lens[i]&^packBlockRaw)]
		if rawAlias && b.lens[i]&packBlockRaw != 0 {
			if sha256.Sum256(p) != b.sums[i] {
				return fmt.Errorf("chunk %x: block %d is corrupt (%w)", sum, i, errChunkCorrupt)
			}
			h.Write(p)
			continue
		}
		buf := packProofBuffer(dst, hi-lo, 0)
		if e := b.decodeBlock(i, p, d, buf, true, nil); e != nil {
			return fmt.Errorf("chunk %x: %w", sum, e)
		}
		h.Write(buf)
	}
	var observed [32]byte
	h.Sum(observed[:0])
	if observed != sum {
		return fmt.Errorf("chunk %x is corrupt (%w)", sum, errChunkCorrupt)
	}
	return nil
}

func fixtures147(tb testing.TB, log uint8, mixed bool) ([]byte, []byte, [32]byte) {
	tb.Helper()
	n := maxPackedChunkBytes
	src := bytes.Repeat([]byte("shared pack proof block locality"), n/31+2)[:n]
	if mixed {
		rng := rand.New(rand.NewSource(147))
		for i, bs := 0, 1<<log; i < n; i += 2 * bs {
			_, e := rng.Read(src[i:min(i+bs, n)])
			if e != nil {
				tb.Fatal(e)
			}
		}
	}
	c := &packCompressor{blockLog: log}
	out, ok := c.encodeBlocked(src)
	if !ok {
		tb.Fatal("fixture not blocked", log, mixed)
	}
	return src, out, sha256.Sum256(src)
}
func TestMA147BlockDigestParity(t *testing.T) {
	for _, log := range []uint8{12, 14, 16, 17} {
		for _, mix := range []bool{false, true} {
			src, stored, sum := fixtures147(t, log, mix)
			decoded, e := decodePackPayloadD(packCodecBlocked, stored, uint32(len(src)), sum, nil, nil, true)
			must147(t, e)
			if !bytes.Equal(src, decoded) {
				t.Fatal("baseline fixture differs")
			}
			for _, alias := range []bool{false, true} {
				var scratch []byte
				must147(t, blockedProof147(stored, uint32(len(src)), sum, &scratch, nil, alias))
				if cap(scratch) > 1<<log && (1<<log) >= 4096 {
					t.Fatal("proof exceeded one block")
				}
				bad := append([]byte(nil), stored...)
				bad[packBlockHeader+4] ^= 0x80
				_, a := decodePackPayloadD(packCodecBlocked, bad, uint32(len(src)), sum, nil, nil, true)
				b := blockedProof147(bad, uint32(len(src)), sum, &scratch, nil, alias)
				if a == nil || b == nil || a.Error() != b.Error() {
					t.Fatalf("verification error differs: %v vs %v", a, b)
				}
			}
		}
	}
}
func BenchmarkMA147BlockDigest(b *testing.B) {
	for _, log := range []uint8{12, 14, 16, 17} {
		for _, mix := range []bool{false, true} {
			src, stored, sum := fixtures147(b, log, mix)
			for _, mode := range []string{"legacy", "reserved-full", "stream", "stream-borrow-raw"} {
				b.Run(fmt.Sprintf("%d/%t/%s", log, mix, mode), func(b *testing.B) {
					var work []byte
					if mode == "reserved-full" {
						work = make([]byte, len(src))
					}
					b.ReportAllocs()
					b.SetBytes(int64(len(src)))
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						var e error
						if mode == "legacy" || mode == "reserved-full" {
							_, e = decodePackPayloadD(packCodecBlocked, stored, uint32(len(src)), sum, work, nil, true)
						} else {
							e = blockedProof147(stored, uint32(len(src)), sum, &work, nil, mode == "stream-borrow-raw")
						}
						if e != nil {
							b.Fatal(e)
						}
					}
				})
			}
		}
	}
}

func TestMA147BlockDictionaryParity(t *testing.T) {
	dictBytes := bytes.Repeat([]byte("prepared dictionary history distinct phrase."), 730)
	d := &packDict{data: dictBytes, sha: sha256.Sum256(dictBytes)}
	c := &packCompressor{blockLog: 16, blk: d}
	src := bytes.Repeat(dictBytes, maxPackedChunkBytes/len(dictBytes)+1)[:maxPackedChunkBytes]
	out, ok := c.encodeBlocked(src)
	if !ok {
		t.Fatal("fixture not compressed")
	}
	sum := sha256.Sum256(src)
	for _, good := range []bool{true, false} {
		var lookup packDictFunc
		if good {
			lookup = func(hash [32]byte) (packDictValue, error) {
				if hash != d.sha {
					t.Fatal("lookup key moved")
				}
				return packDictValue{data: d.data}, nil
			}
		}
		want, e := decodePackPayloadD(packCodecBlocked, out, uint32(len(src)), sum, nil, lookup, true)
		var tmp []byte
		ours := blockedProof147(out, uint32(len(src)), sum, &tmp, lookup, true)
		if good {
			must147(t, e)
			must147(t, ours)
			if !bytes.Equal(want, src) {
				t.Fatal("dictionary baseline differs")
			}
		} else if e == nil || ours == nil || e.Error() != ours.Error() {
			t.Fatal("missing dictionary error differs", e, ours)
		}
	}
}
func must147(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
