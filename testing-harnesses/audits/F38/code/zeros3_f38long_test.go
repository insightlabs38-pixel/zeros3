//go:build f38lab

// F38 lab: store-wide long-range exact identity below components (arm L).
//
// Input: a novel-component stream written by TestF38Probe (F38_DUMP) and its
// ".len" sidecar, i.e. every component the engine's structured encoders would
// store as new, in first-seen order. Arm L re-encodes each component as
// literals plus copies from earlier components, found through a content-defined
// anchor index (gear hash, 32-byte windows, newest wins: bounded, no all-pairs),
// verified byte for byte and extended, then deflated at the engine level.
// Copies may only name bases whose own dependency depth is below the cap.
// Every encoded component is decoded and compared (sha256) before it counts.
//
// Output lines:
//   F38LONG  totals per (minMatch, depthCap): stored bytes, copies, bases per
//            component, transitive bases a 4K read must touch, encode/decode time
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

var f38Gear = func() (g [256]uint64) {
	x := uint64(0x9e3779b97f4a7c15)
	for i := range g {
		x += 0x9e3779b97f4a7c15
		z := x
		z = (z ^ z>>30) * 0xbf58476d1ce4e5b9
		z = (z ^ z>>27) * 0x94d049bb133111eb
		g[i] = z ^ z>>31
	}
	return
}()

type f38Anchor struct {
	comp int32
	off  int32
}

const f38LongWin = 32

// f38Anchors calls fn at every content-defined anchor end position i (window b[i-31:i+1]).
func f38Anchors(b []byte, mask uint64, fn func(i int)) {
	var h uint64
	for i, c := range b {
		h = h<<1 + f38Gear[c]
		if i >= f38LongWin-1 && h&mask == 0 {
			fn(i)
		}
	}
}

func f38WinKey(w []byte) uint64 {
	s := sha256.Sum256(w)
	return binary.LittleEndian.Uint64(s[:8])
}

type f38LongEnc struct {
	enc   []byte
	bases map[int32]bool
}

// f38LongEncode encodes comp c against earlier components.
func f38LongEncode(c int, comps [][]byte, idx map[uint64]f38Anchor, depth []int, minMatch, cap int, mask uint64) f38LongEnc {
	r := comps[c]
	out := f38LongEnc{bases: map[int32]bool{}}
	var e []byte
	lit := 0
	next := 0
	f38Anchors(r, mask, func(i int) {
		st := i - (f38LongWin - 1)
		if st < next {
			return
		}
		a, ok := idx[f38WinKey(r[st:i+1])]
		if !ok || depth[a.comp] >= cap {
			return
		}
		b := comps[a.comp]
		bs := int(a.off)
		if bs+f38LongWin > len(b) || !bytes.Equal(b[bs:bs+f38LongWin], r[st:i+1]) {
			return
		}
		// extend backward (not past pending literals start) and forward
		for st > lit && bs > 0 && r[st-1] == b[bs-1] {
			st--
			bs--
		}
		end, be := i+1, bs+(i+1-st)
		for end < len(r) && be < len(b) && r[end] == b[be] {
			end++
			be++
		}
		if end-st < minMatch {
			return
		}
		e = binary.AppendUvarint(e, uint64(st-lit))
		e = append(e, r[lit:st]...)
		e = binary.AppendUvarint(e, uint64(c-int(a.comp)))
		e = binary.AppendUvarint(e, uint64(bs))
		e = binary.AppendUvarint(e, uint64(end-st))
		out.bases[a.comp] = true
		lit, next = end, end
	})
	if len(out.bases) == 0 {
		return out
	}
	e = binary.AppendUvarint(e, uint64(len(r)-lit))
	e = append(e, r[lit:]...)
	e = binary.AppendUvarint(e, 0) // terminator: zero distance
	out.enc = e
	return out
}

// f38LongDecode is the independent oracle: it rebuilds component c from its
// encoding and the already-verified raw bytes of its bases.
func f38LongDecode(c int, enc []byte, comps [][]byte) ([]byte, error) {
	var out []byte
	p := 0
	rd := func() (uint64, error) {
		v, n := binary.Uvarint(enc[p:])
		if n <= 0 {
			return 0, fmt.Errorf("bad varint at %d", p)
		}
		p += n
		return v, nil
	}
	for {
		ll, err := rd()
		if err != nil {
			return nil, err
		}
		if uint64(len(enc)-p) < ll {
			return nil, fmt.Errorf("short literal")
		}
		out = append(out, enc[p:p+int(ll)]...)
		p += int(ll)
		d, err := rd()
		if err != nil {
			return nil, err
		}
		if d == 0 {
			if p != len(enc) {
				return nil, fmt.Errorf("trailing bytes")
			}
			return out, nil
		}
		off, err := rd()
		if err != nil {
			return nil, err
		}
		n, err := rd()
		if err != nil {
			return nil, err
		}
		j := c - int(d)
		if j < 0 || off+n > uint64(len(comps[j])) {
			return nil, fmt.Errorf("copy out of range")
		}
		out = append(out, comps[j][off:off+n]...)
	}
}

func TestF38Long(t *testing.T) {
	p := os.Getenv("F38_LONG")
	if p == "" {
		t.Skip("set F38_LONG to a novel dump")
	}
	raw, err := os.ReadFile(p)
	mustOK(t, err)
	lens, err := os.ReadFile(p + ".len")
	mustOK(t, err)
	var comps [][]byte
	off := 0
	for _, l := range strings.Fields(string(lens)) {
		n, _ := strconv.Atoi(l)
		comps = append(comps, raw[off:off+n])
		off += n
	}
	if off != len(raw) {
		t.Fatalf("lens cover %d of %d", off, len(raw))
	}
	base := make([]int, len(comps))
	var baseTot int64
	for i, c := range comps {
		base[i] = f38Stored(c)
		baseTot += int64(base[i])
	}
	fmt.Printf("F38LONGBASE\tcomps=%d\traw=%d\tper_comp_deflate=%d\n", len(comps), len(raw), baseTot)
	for _, arm := range []struct{ minMatch, cap int }{{64, 1}, {64, 4}, {32, 4}, {64, 16}} {
		const mask = 1<<4 - 1 // ~1 anchor per 16 bytes
		idx := map[uint64]f38Anchor{}
		depth := make([]int, len(comps))
		var stored, encoded, basesTot int64
		var trans int64
		transOf := make([]map[int32]bool, len(comps))
		var encT, decT time.Duration
		for c := range comps {
			t0 := time.Now()
			le := f38LongEncode(c, comps, idx, depth, arm.minMatch, arm.cap, mask)
			encT += time.Since(t0)
			s := base[c]
			transOf[c] = nil
			if le.enc != nil {
				if es := f38Deflate(le.enc, nil); es < s {
					t1 := time.Now()
					got, err := f38LongDecode(c, le.enc, comps)
					decT += time.Since(t1)
					if err != nil || sha256.Sum256(got) != sha256.Sum256(comps[c]) {
						t.Fatalf("arm %+v comp %d: oracle mismatch (%v)", arm, c, err)
					}
					s = es
					encoded++
					basesTot += int64(len(le.bases))
					tr := map[int32]bool{}
					for b := range le.bases {
						tr[b] = true
						for bb := range transOf[b] {
							tr[bb] = true
						}
						depth[c] = max(depth[c], depth[b]+1)
					}
					transOf[c] = tr
					trans += int64(len(tr))
				}
			}
			stored += int64(s)
			f38Anchors(comps[c], mask, func(i int) {
				idx[f38WinKey(comps[c][i-(f38LongWin-1):i+1])] = f38Anchor{int32(c), int32(i - (f38LongWin - 1))}
			})
		}
		maxd := 0
		for _, d := range depth {
			maxd = max(maxd, d)
		}
		line := fmt.Sprintf("F38LONG\tminMatch=%d\tdepthCap=%d\tstored=%d\tvs_base=%.3f\tencoded_comps=%d\tbases_per_encoded=%.2f\ttrans_bases_per_encoded=%.2f\tmax_depth=%d\tindex_entries=%d\tenc_ms=%d\tdec_ms=%d",
			arm.minMatch, arm.cap, stored, float64(stored)/float64(baseTot), encoded, float64(basesTot)/float64(max(encoded, 1)), float64(trans)/float64(max(encoded, 1)), maxd, len(idx), encT.Milliseconds(), decT.Milliseconds())
		fmt.Println(line)
	}
}
