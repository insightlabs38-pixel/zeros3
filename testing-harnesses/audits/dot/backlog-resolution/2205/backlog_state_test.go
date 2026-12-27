package flate

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/bits"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

type snap2205 struct {
	tail  []byte
	masks [3][]byte
}

func capture2205(e *fastEncL6) (snap2205, error) {
	start := max(len(e.hist)-maxMatchOffset, 0)
	tail := e.hist[start:]
	x := snap2205{tail: bytes.Clone(tail)}
	for i := range x.masks {
		x.masks[i] = make([]byte, (len(tail)+7)/8)
	}
	mark := func(offset int32, key int, which int, hashBytes uint8) error {
		pos := int(offset-e.cur) - start
		if pos < 0 || pos >= len(tail) {
			return nil
		}
		if pos+int(hashBytes) > len(tail) {
			return fmt.Errorf("live entry has no hash body")
		}
		var v uint64
		for j := 0; j < int(hashBytes); j++ {
			v |= uint64(tail[pos+j]) << uint(8*j)
		}
		if int(hashLen(v, tableBits, hashBytes)) != key {
			return fmt.Errorf("actual active position key mismatch field=%d pos=%d", which, pos)
		}
		x.masks[which][pos/8] |= 1 << uint(pos%8)
		return nil
	}
	for i := range e.table {
		if err := mark(e.table[i].offset, i, 0, 4); err != nil {
			return x, err
		}
		if err := mark(e.bTable[i].cur.offset, i, 1, 7); err != nil {
			return x, err
		}
		if err := mark(e.bTable[i].prev.offset, i, 2, 7); err != nil {
			return x, err
		}
	}
	return x, nil
}
func reconstruct2205(x snap2205) (*fastEncL6, error) {
	e := &fastEncL6{fastGen: fastGen{cur: 1 << 20, hist: make([]byte, len(x.tail), allocHistory)}}
	copy(e.hist, x.tail)
	for which, m := range x.masks {
		n := 4
		if which != 0 {
			n = 7
		}
		for i, b := range m {
			for b != 0 {
				j := bits.TrailingZeros8(b)
				b &= b - 1
				pos := i*8 + j
				if pos+n > len(x.tail) {
					return nil, fmt.Errorf("position out of tail")
				}
				var v uint64
				for k := 0; k < n; k++ {
					v |= uint64(x.tail[pos+k]) << uint(8*k)
				}
				h := hashLen(v, tableBits, uint8(n))
				off := e.cur + int32(pos)
				var dst *tableEntry
				switch which {
				case 0:
					dst = &e.table[h]
				case 1:
					dst = &e.bTable[h].cur
				case 2:
					dst = &e.bTable[h].prev
				}
				if dst.offset != 0 {
					return nil, fmt.Errorf("two positions for same field/key")
				}
				dst.offset = off
			}
		}
	}
	return e, nil
}
func same2205(a, b snap2205) bool {
	if !bytes.Equal(a.tail, b.tail) {
		return false
	}
	for i := range a.masks {
		if !bytes.Equal(a.masks[i], b.masks[i]) {
			return false
		}
	}
	return true
}

func packDelta2205(b []byte) (int, int, int, error) {
	var c bytes.Buffer
	w, e := NewWriter(&c, BestSpeed)
	if e != nil {
		return 0, 0, 0, e
	}
	if _, e = w.Write(b); e != nil {
		return 0, 0, 0, e
	}
	if e = w.Close(); e != nil {
		return 0, 0, 0, e
	}
	r := NewReader(bytes.NewReader(c.Bytes()))
	var out bytes.Buffer
	_, e = out.ReadFrom(r)
	r.Close()
	if e != nil || !bytes.Equal(out.Bytes(), b) {
		return 0, 0, 0, fmt.Errorf("mask correction roundtrip")
	}
	sparse := []byte{}
	last := -1
	ones := 0
	for i, v := range b {
		if v != 0 {
			sparse = binary.AppendUvarint(sparse, uint64(i-last))
			sparse = append(sparse, v)
			last = i
			ones += bits.OnesCount8(v)
		}
	}
	dec := make([]byte, len(b))
	pos := -1
	for i := 0; i < len(sparse); {
		n, k := binary.Uvarint(sparse[i:])
		if k <= 0 || n == 0 || i+k >= len(sparse) {
			return 0, 0, 0, fmt.Errorf("sparse correction")
		}
		i += k
		pos += int(n)
		if pos >= len(dec) {
			return 0, 0, 0, fmt.Errorf("sparse correction bounds")
		}
		dec[pos] = sparse[i]
		i++
	}
	if !bytes.Equal(dec, b) {
		return 0, 0, 0, fmt.Errorf("sparse correction identity")
	}
	return c.Len(), len(sparse), ones, nil
}
func TestBacklogGo127StateCorrection2205(t *testing.T) {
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
			enc := &fastEncL6{fastGen: fastGen{cur: maxStoreBlockSize}}
			var tok, tok2, primeTok tokens
			type tally struct{ blocks, zero, compressed, sparse, chosen, bits, maxBytes, uncorrectedTokens int64 }
			stats := map[int]*tally{1: {}, 2: {}}
			start := time.Now()
			for i := 0; i < len(b); i += maxStoreBlockSize {
				in := b[i:min(len(b), i+maxStoreBlockSize)]
				actual, e := capture2205(enc)
				must(e)
				tok.Reset()
				enc.encode(&tok, in)
				if i == 0 {
					continue
				}
				for _, k := range []int{1, 2} {
					a := stats[k]
					a.blocks++
					prime := &fastEncL6{fastGen: fastGen{cur: maxStoreBlockSize}}
					for j := max(0, i-k*maxStoreBlockSize); j < i; j += maxStoreBlockSize {
						primeTok.Reset()
						prime.encode(&primeTok, b[j:j+maxStoreBlockSize])
					}
					guess, e := capture2205(prime)
					must(e)
					if !bytes.Equal(guess.tail, actual.tail) {
						t.Fatal("same actual dictionary")
					}
					corrected := snap2205{tail: guess.tail}
					var delta []byte
					for l := range actual.masks {
						m := bytes.Clone(guess.masks[l])
						d := make([]byte, len(m))
						for j := range m {
							d[j] = m[j] ^ actual.masks[l][j]
							m[j] ^= d[j]
						}
						delta = append(delta, d...)
						corrected.masks[l] = m
					}
					if !same2205(actual, corrected) {
						t.Fatal("effective state correction")
					}
					c, s, n, e := packDelta2205(delta)
					must(e)
					a.bits += int64(n)
					a.compressed += int64(c)
					a.sparse += int64(s)
					chosen := min(c, s) + 1
					if n == 0 {
						a.zero++
						chosen = 1
					}
					a.chosen += int64(chosen)
					a.maxBytes = max(a.maxBytes, int64(chosen))
					tok2.Reset()
					prime.encode(&tok2, in)
					if tok.n == tok2.n && slices.Equal(tok.tokens[:tok.n], tok2.tokens[:tok2.n]) {
						a.uncorrectedTokens++
					}
					restored, e := reconstruct2205(corrected)
					must(e)
					tok2.Reset()
					restored.encode(&tok2, in)
					if tok.n != tok2.n || tok.litHist != tok2.litHist || tok.offHist != tok2.offHist || tok.extraHist != tok2.extraHist || !slices.Equal(tok.tokens[:tok.n], tok2.tokens[:tok2.n]) {
						t.Fatal("corrected exact target token identity")
					}
				}
			}
			for _, k := range []int{1, 2} {
				a := stats[k]
				t.Logf("actual source=%s bytes=%d sha=%x primed=%d blocks=%d zero_mask_delta=%d changed_bits=%d flate1_bytes=%d sparse_bytes=%d chosen_bytes_including_kind=%d max=%d exact_tokens_without_correction=%d elapsed=%v", p, len(b), sha256.Sum256(b), k, a.blocks, a.zero, a.bits, a.compressed, a.sparse, a.chosen, a.maxBytes, a.uncorrectedTokens, time.Since(start))
			}
		})
	}
}
