package flate

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/bits"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

type snap2204 struct {
	tail  []byte
	masks [3][]byte
}

func capture2204(e *fastEncL6) (snap2204, error) {
	start := max(len(e.hist)-maxMatchOffset, 0)
	tail := e.hist[start:]
	x := snap2204{tail: bytes.Clone(tail)}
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
func reconstruct2204(x snap2204) (*fastEncL6, error) {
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
func same2204(a, b snap2204) bool {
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
func TestBacklogGo127ExactCompactState2204(t *testing.T) {
	if runtime.Version() != "go1.27.0" {
		t.Fatal("pinned official toolchain required", runtime.Version())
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
			var tokensA, tokensB tokens
			var raw, compressed, entries, blocks, empty int64
			var maxBytes int
			start := time.Now()
			for i := 0; i < len(b); i += maxStoreBlockSize {
				in := b[i:min(len(b), i+maxStoreBlockSize)]
				x, e := capture2204(enc)
				must(e)
				other, e := reconstruct2204(x)
				must(e)
				tokensA.Reset()
				tokensB.Reset()
				enc.encode(&tokensA, in)
				other.encode(&tokensB, in)
				if tokensA.n != tokensB.n || tokensA.nFilled != tokensB.nFilled || tokensA.extraHist != tokensB.extraHist || tokensA.offHist != tokensB.offHist || tokensA.litHist != tokensB.litHist || !slices.Equal(tokensA.tokens[:tokensA.n], tokensB.tokens[:tokensB.n]) {
					t.Fatalf("exact token/histogram mismatch block=%d", i/maxStoreBlockSize)
				}
				a, e := capture2204(enc)
				must(e)
				c, e := capture2204(other)
				must(e)
				if !same2204(a, c) {
					t.Fatalf("next effective state mismatch block=%d", i/maxStoreBlockSize)
				}
				if i == 0 {
					continue
				}
				var masks []byte
				for _, m := range x.masks {
					masks = append(masks, m...)
					for _, v := range m {
						entries += int64(bits.OnesCount8(v))
					}
				}
				var cbuf bytes.Buffer
				w, e := NewWriter(&cbuf, BestSpeed)
				must(e)
				_, e = w.Write(masks)
				must(e)
				must(w.Close())
				rd := NewReader(bytes.NewReader(cbuf.Bytes()))
				var dec bytes.Buffer
				_, e = dec.ReadFrom(rd)
				rd.Close()
				must(e)
				if !bytes.Equal(dec.Bytes(), masks) {
					t.Fatal("serialized state masks")
				}
				raw += int64(len(masks))
				compressed += int64(cbuf.Len())
				maxBytes = max(maxBytes, cbuf.Len())
				blocks++
				if tokensA.n == 0 {
					empty++
				}
			}
			t.Logf("actual pinned state source=%s bytes=%d sha=%x blocks=%d entries=%d masks_raw=%d masks_flate1=%d max_compressed=%d no_match_blocks=%d elapsed=%v effective_table_full_bytes=%d", p, len(b), sha256.Sum256(b), blocks, entries, raw, compressed, maxBytes, empty, time.Since(start), tableSize*12)
		})
	}
}
