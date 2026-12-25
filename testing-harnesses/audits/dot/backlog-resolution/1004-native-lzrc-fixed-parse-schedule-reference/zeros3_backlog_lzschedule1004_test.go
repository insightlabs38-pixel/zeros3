package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

type ev1004 struct {
	id        int
	bit, v, n uint32
}
type trace1004 struct {
	ev      []ev1004
	initial []uint16
	ids     map[*uint16]int
}

func (t *trace1004) bit(p *uint16, b uint32) {
	id, ok := t.ids[p]
	if !ok {
		id = len(t.initial)
		t.ids[p] = id
		t.initial = append(t.initial, *p)
	}
	t.ev = append(t.ev, ev1004{id: id, bit: b})
}
func (t *trace1004) direct(v, n uint32) { t.ev = append(t.ev, ev1004{id: -1, v: v, n: n}) }
func shift1004(mode, count, total int, initial uint16, primed bool) uint {
	switch mode {
	case 1:
		if count < 2 {
			return 2
		}
		if count < 4 {
			return 3
		}
		if count < 8 {
			return 4
		}
		if count < 32 {
			return 5
		}
		return 6
	case 2:
		if count < 8 {
			return 4
		}
		return 5
	case 3:
		if total < 256 {
			return 3
		}
		if total < 2048 {
			return 4
		}
		return 5
	case 4:
		if primed {
			return 5
		}
		if count < 4 {
			return 3
		}
		if count < 16 {
			return 4
		}
		return 5
	case 5:
		if initial == rcProbInit && count < 4 {
			return 3
		}
		if initial == rcProbInit && count < 16 {
			return 4
		}
		return 5
	}
	return 5
}
func recode1004(t *trace1004, mode int, primed bool) ([]byte, error) {
	p := append([]uint16(nil), t.initial...)
	counts := make([]int, len(p))
	var enc rcEnc
	enc.reset(nil)
	total := 0
	for _, x := range t.ev {
		if x.id < 0 {
			enc.direct(x.v, x.n)
			total += int(x.n)
			continue
		}
		id := x.id
		pv := p[id]
		m := shift1004(mode, counts[id], total, t.initial[id], primed)
		if pv == 0 || pv >= 1<<rcProbBits {
			return nil, fmt.Errorf("range prob")
		}
		bound := (enc.rng >> rcProbBits) * uint32(pv)
		if x.bit == 0 {
			enc.rng = bound
			p[id] += (1<<rcProbBits - pv) >> m
		} else {
			enc.low += uint64(bound)
			enc.rng -= bound
			p[id] -= pv >> m
		}
		if enc.rng < rcTop {
			enc.rng <<= 8
			enc.shiftLow()
		}
		counts[id]++
		total++
	}
	return enc.finish(), nil
}

// The recorded context/direct-bit sequence is supplied to this reference
// decoder; this verifies an alternate range stream, not a replacement full
// LZ parser/decoder or compatible native representation.
func decodeTrace1004(t *trace1004, wire []byte, mode int, primed bool) error {
	if len(wire) < 4 {
		return fmt.Errorf("short")
	}
	p := append([]uint16(nil), t.initial...)
	counts := make([]int, len(p))
	ip := 4
	rg, code := uint32(0xffffffff), binary.BigEndian.Uint32(wire)
	total := 0
	norm := func() {
		if rg < rcTop {
			rg <<= 8
			code = code<<8 | rcIn(wire, ip)
			ip++
		}
	}
	for _, x := range t.ev {
		if x.id < 0 {
			var got uint32
			for i := x.n; i > 0; i-- {
				norm()
				rg >>= 1
				got <<= 1
				if code >= rg {
					code -= rg
					got |= 1
				}
			}
			if got != x.v&uint32((uint64(1)<<x.n)-1) {
				return fmt.Errorf("direct")
			}
			total += int(x.n)
			continue
		}
		norm()
		id := x.id
		pv := p[id]
		bound := (rg >> rcProbBits) * uint32(pv)
		m := shift1004(mode, counts[id], total, t.initial[id], primed)
		var b uint32
		if code < bound {
			rg = bound
			p[id] += (1<<rcProbBits - pv) >> m
		} else {
			code -= bound
			rg -= bound
			p[id] -= pv >> m
			b = 1
		}
		if b != x.bit {
			return fmt.Errorf("bit mismatch")
		}
		counts[id]++
		total++
	}
	norm()
	if ip != len(wire) {
		return fmt.Errorf("input consumption %d/%d", ip, len(wire))
	}
	return nil
}
func TestBacklogLZSchedule1004(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_1004_ROOT")
	files := []string{"wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "ingest84/corpus/real-cldr-crd-concat", "elf116-corpus/rg-15.0.0.elf", "dex111-corpus/calendar-23.dex", "fused684-study/qkv.safetensors", "dex111-corpus/calendar-23.apk"}
	enc := newLZRCEncoder()
	for fi, f := range files {
		raw, e := os.ReadFile(filepath.Join(w, f))
		if e != nil {
			t.Fatal(e)
		}
		for _, n := range []int{16384, 65536} {
			for sample := 0; sample < 4; sample++ {
				off := n + (len(raw)-2*n)*(sample+1)/5
				data := raw[off : off+n]
				dict := raw[off-n : off]
				for _, primed := range []bool{false, true} {
					var model lzrcModel
					model.reset()
					var prefix []byte
					if primed {
						enc.setDict(nil, nil)
						_, ok := enc.encodeBlock(nil, dict, len(dict)*2+64)
						if !ok {
							t.Fatal("dict setup")
						}
						model = enc.lzrcModel
						prefix = dict
						enc.setDict(dict, &model)
					} else {
						enc.setDict(nil, nil)
					}
					tr := trace1004{ids: map[*uint16]int{}}
					rcBitTrace1004 = tr.bit
					rcDirectTrace1004 = tr.direct
					wire, ok := enc.encodeBlock(nil, data, len(data)*2+64)
					rcBitTrace1004 = nil
					rcDirectTrace1004 = nil
					if !ok {
						t.Fatal("native encode")
					}
					dec := model
					whole := append(bytes.Clone(prefix), make([]byte, len(data))...)
					if e := lzrcDecode(whole, len(prefix), wire, &dec); e != nil || !bytes.Equal(whole[len(prefix):], data) {
						t.Fatal("native original proof", f, e)
					}
					sizes := [6]int{}
					for m := range sizes {
						alt, e := recode1004(&tr, m, primed)
						if e != nil {
							t.Fatal(e)
						}
						if m == 0 && !bytes.Equal(alt, wire) {
							t.Fatal("exact native baseline recode", f)
						}
						if e = decodeTrace1004(&tr, alt, m, primed); e != nil {
							t.Fatal("exact recorded events", f, m, e)
						}
						sizes[m] = len(alt)
					}
					t.Logf("schedule1004 family=%d size=%d sample=%d primed=%v states=%d events=%d sizes=%v source=%x wire=%x", fi, n, sample, primed, len(tr.initial), len(tr.ev), sizes, sha256.Sum256(data), sha256.Sum256(wire))
				}
			}
		}
	}
}
