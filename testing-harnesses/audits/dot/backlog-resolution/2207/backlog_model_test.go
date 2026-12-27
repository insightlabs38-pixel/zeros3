package flate

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/bits"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type snap2207 struct {
	tail  []byte
	masks [3][]byte
}

func capture2207(e *fastEncL6) (snap2207, error) {
	start := max(len(e.hist)-maxMatchOffset, 0)
	tail := e.hist[start:]
	x := snap2207{tail: bytes.Clone(tail)}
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
func reconstruct2207(x snap2207) (*fastEncL6, error) {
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
func same2207(a, b snap2207) bool {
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

func restoreFrozen2207(x snap2207) (*f27FastEncL6, error) {
	e := &f27FastEncL6{f27FastGen: f27FastGen{cur: 1 << 20, hist: make([]byte, len(x.tail), f27AllocHistory)}}
	copy(e.hist, x.tail)
	for wh, m := range x.masks {
		n := 4
		if wh != 0 {
			n = 7
		}
		for i, b := range m {
			for b != 0 {
				j := bits.TrailingZeros8(b)
				b &= b - 1
				pos := 8*i + j
				if pos+n > len(x.tail) {
					return nil, fmt.Errorf("state range")
				}
				var v uint64
				for k := 0; k < n; k++ {
					v |= uint64(x.tail[pos+k]) << uint(8*k)
				}
				h := f27HashLen(v, f27TableBits, uint8(n))
				var dst *f27TableEntry
				switch wh {
				case 0:
					dst = &e.table[h]
				case 1:
					dst = &e.bTable[h].cur
				case 2:
					dst = &e.bTable[h].prev
				}
				if dst.offset != 0 {
					return nil, fmt.Errorf("duplicate hash bucket")
				}
				dst.offset = e.cur + int32(pos)
			}
		}
	}
	return e, nil
}
func tokensMatch2207(orig *tokens, model *f27Tokens) bool {
	if orig.n != model.n || orig.litHist != model.litHist {
		return false
	}
	for i, t := range orig.tokens[:orig.n] {
		var want f27Token
		if t.typ() == matchType {
			want = f27Token(1<<31 | uint32(int(t.length())+baseMatchLength)<<16 | uint32(t)&matchOffsetOnlyMask)
		} else {
			want = f27Token(t.literal())
		}
		if model.tokens[i] != want {
			return false
		}
	}
	return true
}
func TestBacklogFrozenGo127Matcher2207(t *testing.T) {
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
			orig := &fastEncL6{fastGen: fastGen{cur: maxStoreBlockSize}}
			frozen := &f27FastEncL6{f27FastGen: f27FastGen{cur: f27MaxStoreBlockSize}}
			var a tokens
			var m, r f27Tokens
			var n int
			start := time.Now()
			for i := 0; i < len(b); i += maxStoreBlockSize {
				in := b[i:min(len(b), i+maxStoreBlockSize)]
				x, e := capture2207(orig)
				must(e)
				restored, e := restoreFrozen2207(x)
				must(e)
				a.Reset()
				m.reset()
				r.reset()
				orig.encode(&a, in)
				frozen.encode(&m, in)
				restored.encode(&r, in)
				if !tokensMatch2207(&a, &m) || !tokensMatch2207(&a, &r) {
					t.Fatalf("frozen token identity block=%d", i/maxStoreBlockSize)
				}
				if orig.cur != frozen.cur || !bytes.Equal(orig.hist, frozen.hist) {
					t.Fatal("frozen history")
				}
				for j := range orig.table {
					if orig.table[j].offset != frozen.table[j].offset || orig.bTable[j].cur.offset != frozen.bTable[j].cur.offset || orig.bTable[j].prev.offset != frozen.bTable[j].prev.offset {
						t.Fatalf("frozen table identity block=%d index=%d", i/maxStoreBlockSize, j)
					}
				}
				n++
			}
			t.Logf("actual frozen matcher source=%s bytes=%d SHA=%x exact sequential+snapshot=%d wall=%v", p, len(b), sha256.Sum256(b), n, time.Since(start))
		})
	}
}
