package main

// DF76 LZRC tests: the DF76 decoder against the DF75 decoder it replaced
// (lzrcDecodeRef, kept here as the oracle), an independent stream vector
// written by xz, the repeat screen, and encoder round trips through the
// two-step parse.

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	mrand "math/rand"
	"slices"
	"strings"
	"testing"
)

// ---- reference decoder (DF75, zeros3.go before DF76) --------------------------

type rcDecRef struct {
	rng, code uint32
	in        []byte
	pos       int
}

func (d *rcDecRef) init(in []byte) bool {
	if len(in) < 4 {
		return false
	}
	d.in, d.pos, d.rng, d.code = in, 4, 0xFFFFFFFF, binary.BigEndian.Uint32(in)
	return d.code != 0xFFFFFFFF
}

// next returns the next input byte; past the end it returns zero and pos
// keeps counting, so the caller's final check fails.
func (d *rcDecRef) next() uint32 {
	p := d.pos
	d.pos++
	if p < len(d.in) {
		return uint32(d.in[p])
	}
	return 0
}

func (d *rcDecRef) bit(p *uint16) uint32 {
	pv := uint32(*p)
	bound := (d.rng >> rcProbBits) * pv
	zero := uint32((int64(d.code) - int64(bound)) >> 63) // all ones when the bit is 0
	d.rng = bound&zero | (d.rng-bound)&^zero
	d.code -= bound &^ zero
	*p = uint16(pv + ((1<<rcProbBits-pv)>>rcMoveBits)&zero - (pv>>rcMoveBits)&^zero)
	if d.rng < rcTop {
		d.fill()
	}
	return 1 &^ zero
}

func (d *rcDecRef) fill() {
	d.rng <<= 8
	d.code = d.code<<8 | d.next()
}

func (d *rcDecRef) direct(n uint32) uint32 {
	var v uint32
	for ; n > 0; n-- {
		d.rng >>= 1
		var b uint32
		if d.code >= d.rng {
			d.code -= d.rng
			b = 1
		}
		v = v<<1 | b
		if d.rng < rcTop {
			d.rng <<= 8
			d.code = d.code<<8 | d.next()
		}
	}
	return v
}

func (d *rcDecRef) tree(p []uint16, n uint32) uint32 {
	m := uint32(1)
	for range n {
		m = m<<1 | d.bit(&p[m])
	}
	return m - 1<<n
}

func (d *rcDecRef) reverse(p []uint16, n uint32) uint32 {
	m, v := uint32(1), uint32(0)
	for i := range n {
		b := d.bit(&p[m])
		m = m<<1 | b
		v |= b << i
	}
	return v
}

func (d *rcDecRef) length(l *lzrcLenProbs, ps uint32) uint32 {
	if d.bit(&l.choice) == 0 {
		return d.tree(l.low[ps][:], 3)
	}
	if d.bit(&l.choice2) == 0 {
		return 8 + d.tree(l.mid[ps][:], 3)
	}
	return 16 + d.tree(l.high[:], 8)
}

// lzrcDecodeRef decodes src into win[start:], whose prefix win[:start] is the
// dictionary; m is the starting model and is left in its final state.
func lzrcDecodeRef(win []byte, start int, src []byte, m *lzrcModel) error {
	var d rcDecRef
	if !d.init(src) {
		return errLZRC
	}
	p := &m.p
	state, reps := m.state, m.reps
	pos, end := start, len(win)
	for pos < end {
		ps := uint32(pos) & (lzrcPosStates - 1)
		if d.bit(&p.isMatch[state<<lzrcPosBits+ps]) == 0 {
			var prev uint32
			if pos > 0 {
				prev = uint32(win[pos-1])
			}
			probs := p.lit[0x300*(prev>>(8-lzrcLitBits)):][:0x300]
			sym := uint32(1)
			// The literal's eight bits are the hot loop: the range coder runs in locals.
			rng, code, in, ip := d.rng, d.code, d.in, d.pos
			if state >= 7 {
				mb := uint32(win[pos-int(reps[0])])
				offs := uint32(0x100)
				for sym < 0x100 {
					mb <<= 1
					bit := offs
					offs &= mb
					pr := &probs[offs+bit+sym]
					pv := uint32(*pr)
					bound := (rng >> rcProbBits) * pv
					zero := uint32((int64(code) - int64(bound)) >> 63)
					rng = bound&zero | (rng-bound)&^zero
					code -= bound &^ zero
					*pr = uint16(pv + ((1<<rcProbBits-pv)>>rcMoveBits)&zero - (pv>>rcMoveBits)&^zero)
					sym = sym<<1 | 1&^zero
					offs ^= bit & zero
					if rng < rcTop {
						var c uint32
						if ip < len(in) {
							c = uint32(in[ip])
						}
						ip++
						rng, code = rng<<8, code<<8|c
					}
				}
			} else {
				for sym < 0x100 {
					// Branch-free: a literal's bits are close to unpredictable.
					pr := &probs[sym]
					pv := uint32(*pr)
					bound := (rng >> rcProbBits) * pv
					zero := uint32((int64(code) - int64(bound)) >> 63) // all ones when the bit is 0
					rng = bound&zero | (rng-bound)&^zero
					code -= bound &^ zero
					*pr = uint16(pv + ((1<<rcProbBits-pv)>>rcMoveBits)&zero - (pv>>rcMoveBits)&^zero)
					sym = sym<<1 | 1&^zero
					if rng < rcTop {
						var c uint32
						if ip < len(in) {
							c = uint32(in[ip])
						}
						ip++
						rng, code = rng<<8, code<<8|c
					}
				}
			}
			d.rng, d.code, d.pos = rng, code, ip
			win[pos] = byte(sym)
			pos++
			state = lzrcLitState(state)
			continue
		}
		var n uint32
		if d.bit(&p.isRep[state]) == 0 {
			n = d.length(&p.mlen, ps) + lzrcMinMatch
			ls := min(n-lzrcMinMatch, lzrcLenStates-1)
			slot := d.tree(p.slot[ls][:], 6)
			dist := slot
			if slot >= 4 {
				fb := slot>>1 - 1
				dist = (2 | slot&1) << fb
				if slot < lzrcEndPosModel {
					dist += d.reverse(p.special[dist-slot:], fb)
				} else {
					dist += d.direct(fb-lzrcAlignBits) << lzrcAlignBits
					dist += d.reverse(p.align[:], lzrcAlignBits)
				}
			}
			if dist >= 1<<31 {
				return errLZRC
			}
			reps = [4]uint32{dist + 1, reps[0], reps[1], reps[2]}
			state = lzrcMatchState(state)
		} else {
			if d.bit(&p.isRepG0[state]) == 0 {
				if d.bit(&p.isRep0Long[state<<lzrcPosBits+ps]) == 0 {
					if int(reps[0]) > pos {
						return errLZRC
					}
					win[pos] = win[pos-int(reps[0])]
					pos++
					state = lzrcShortState(state)
					continue
				}
			} else {
				var r uint32
				if d.bit(&p.isRepG1[state]) == 0 {
					r = reps[1]
				} else {
					if d.bit(&p.isRepG2[state]) == 0 {
						r = reps[2]
					} else {
						r, reps[3] = reps[3], reps[2]
					}
					reps[2] = reps[1]
				}
				reps[1], reps[0] = reps[0], r
			}
			n = d.length(&p.rlen, ps) + lzrcMinMatch
			state = lzrcRepState(state)
		}
		dist := int(reps[0])
		if dist > pos || int(n) > end-pos {
			return errLZRC
		}
		if dist >= int(n) {
			copy(win[pos:pos+int(n)], win[pos-dist:])
		} else {
			for i := range int(n) {
				win[pos+i] = win[pos-dist+i]
			}
		}
		pos += int(n)
	}
	if d.pos != len(d.in) {
		return errLZRC
	}
	m.state, m.reps = state, reps
	return nil
}

// df76Inputs are df23Inputs plus the vector input and records that differ in
// one byte (where the two-step parse applies).
func df76Inputs() map[string][]byte {
	in := df23Inputs()
	in["vector"] = df76VectorInput()
	var recs []byte
	for i := range 400 {
		recs = append(recs, fmt.Sprintf(`{"id":%05d,"bucket":"photos","size":%d,"etag":"%x"}`+"\n", i, i*37, i*7919)...)
	}
	in["records"] = recs
	return in
}

// TestDF76DecodeDifferential: the DF76 decoder and the reference agree on
// output, final model and refusal for valid, truncated, extended and mutated
// streams, with and without a dictionary prefix and its warm model.
func TestDF76DecodeDifferential(t *testing.T) {
	rng := mrand.New(mrand.NewSource(76))
	nd := newNativeDict([]byte(strings.Repeat("the quick brown fox jumps over the lazy dog 0123456789 ", 40)), nil)
	if nd == nil {
		t.Fatal("dictionary")
	}
	check := func(name string, win0 []byte, start int, src []byte, m0 lzrcModel) {
		w1, w2 := slices.Clone(win0), slices.Clone(win0)
		m1, m2 := m0, m0
		e1, e2 := lzrcDecode(w1, start, src, &m1), lzrcDecodeRef(w2, start, src, &m2)
		if (e1 == nil) != (e2 == nil) {
			t.Fatalf("%s: errors differ: %v vs reference %v", name, e1, e2)
		}
		if e1 == nil && (!bytes.Equal(w1, w2) || m1 != m2) {
			t.Fatalf("%s: output or model differs from the reference", name)
		}
	}
	for name, data := range df76Inputs() {
		for _, useDict := range []bool{false, true} {
			e := newLZRCEncoder()
			var m lzrcModel
			m.reset()
			var pre []byte
			if useDict {
				e.setDict(nd.data, nd.model)
				m, pre = *nd.model, nd.data
			}
			out, ok := e.encodeBlock(nil, data, len(data)+len(data)/8+64)
			if !ok {
				t.Fatalf("%s: not coded", name)
			}
			win := append(slices.Clone(pre), make([]byte, len(data))...)
			w, mm := slices.Clone(win), m
			if err := lzrcDecode(w, len(pre), out, &mm); err != nil || !bytes.Equal(w[len(pre):], data) || !bytes.Equal(w[:len(pre)], pre) {
				t.Fatalf("%s dict=%v: round trip: %v", name, useDict, err)
			}
			check(name+" valid", win, len(pre), out, m)
			check(name+" short window", win[:len(win)-1], len(pre), out, m)
			check(name+" long window", append(slices.Clone(win), 0), len(pre), out, m)
			for cut := range min(len(out), 12) {
				check(fmt.Sprint(name, " truncated ", cut), win, len(pre), out[:len(out)-cut], m)
			}
			check(name+" extra byte", win, len(pre), append(slices.Clone(out), 0), m)
			for range 40 {
				b := slices.Clone(out)
				for range 1 + rng.Intn(3) {
					b[rng.Intn(len(b))] ^= byte(1 + rng.Intn(255))
				}
				check(name+" mutated", win, len(pre), b, m)
			}
		}
	}
	for range 3000 {
		b := make([]byte, 4+rng.Intn(64))
		rng.Read(b)
		var m lzrcModel
		m.reset()
		check("random stream", make([]byte, 1+rng.Intn(300)), 0, b, m)
	}
}

// FuzzDF76DecodeDifferential: arbitrary streams and prefixes decode
// identically (output, model, refusal) under the DF76 decoder and the reference.
func FuzzDF76DecodeDifferential(f *testing.F) {
	for _, v := range df76Inputs() {
		if out, ok := newLZRCEncoder().encodeBlock(nil, v, len(v)+len(v)/8+64); ok {
			f.Add(out, uint16(len(v)), uint8(0))
		}
	}
	f.Fuzz(func(t *testing.T, src []byte, n uint16, pre uint8) {
		var m lzrcModel
		m.reset()
		win := make([]byte, int(pre)+int(n)%4096)
		for i := range int(pre) {
			win[i] = byte(i * 7)
		}
		w1, w2 := slices.Clone(win), slices.Clone(win)
		m1, m2 := m, m
		e1, e2 := lzrcDecode(w1, int(pre), src, &m1), lzrcDecodeRef(w2, int(pre), src, &m2)
		if (e1 == nil) != (e2 == nil) || e1 == nil && (!bytes.Equal(w1, w2) || m1 != m2) {
			t.Fatalf("decoders differ: %v vs reference %v", e1, e2)
		}
	})
}

// df76VectorInput is the input of df76XZVector: words, far copies, noise and
// runs from a fixed seed (math/rand's Go 1 sequence).
func df76VectorInput() []byte {
	r := mrand.New(mrand.NewSource(7600))
	words := []string{"bucket", "object", "pack", "record", "block", "range", "coder", "literal", "match", "distance", " ", "\n", "{\"key\":", "\"value\"", "0x", "\t"}
	var b []byte
	for len(b) < 14000 {
		switch r.Intn(6) {
		case 0, 1, 2:
			b = append(b, words[r.Intn(len(words))]...)
		case 3: // a copy from far back (direct distance bits)
			if len(b) > 4000 {
				o := r.Intn(len(b) - 64)
				b = append(b, b[o:o+8+r.Intn(48)]...)
			}
		case 4: // noise
			for range 1 + r.Intn(12) {
				b = append(b, byte(r.Intn(256)))
			}
		case 5: // a run
			c := byte(r.Intn(256))
			for range 2 + r.Intn(30) {
				b = append(b, c)
			}
		}
	}
	return b
}

// df76XZVector is df76VectorInput coded by XZ Utils 5.4.5, an independent
// LZMA encoder (xz --format=lzma --lzma1=preset=9e,lc=3,lp=0,pb=2): a 13-byte
// header, then the range coder's stream, which closes with an end marker.
const df76XZVector = "" +
	"XQAAAAT//////////wA2Gkru5k/M/Eee8YHLJt+drk7RGMKoM0bKJm3jz6FoEqBiwa73XILJfNf5CnqBzM/lkljQ9DHOPgFFSS3b" +
	"A4m9Nf2p3qh/lH1cvcpTCadChw0d9EMeafp39gRkVnz1O35QFtL09cfheoGYJygYaDMeIDbBMSU0FgHYymtgGYRvtymADdHnRCxH" +
	"Z4TbHk4HVCXDemb17+BLuEWRVbcUuAHPTMAoWEHizb5BQNzRJjBN3ChGtYPJpppxuEgZn8n8HfOlTIcbwDOZyJQ2TAd7dot6sLwi" +
	"EYCA9K3nOs6evYdBxrDWCeAFxcyLfw1tn5eFdBj1r3+El39+Vj8aAcXSYTeSChAfYdncpxwEtMHN9DW7qK+4zwx+L0t0gBpdNDLM" +
	"iMcmQghUERPJCAefL8J6+gErHb9lpUKp209oNFIDlbu5/aR9n3WLBJJgmOJPj9MXAIfzXU2U7q44soQ3OScjU2s1SzBU01vUmI6v" +
	"IkT27NRjR7fQvoI0cTOYQQ5D294rtOWvTF2ql8FzaBVsWyQkGN9wZaqeOULhZpZcTN/o1ybfpYGn7lth20z3X2G6s1hu9moz9nb7" +
	"ZbMf44lQ4ISXnHlWKhpqVJPcyV0j8qcfbN4rjQFskwX8E/RObAZRsByuO6Onme6qJzKqsoAVlYYsS33R0ZZ3PexAmkdKs/THzoUZ" +
	"EjKKjAN+WRPBSYpwNWfB4ShkXZilc2qlv4hgP+6d/NgJkqMUP8LfoWe1vajMWCEiCjgje7Al90QwrOxi6HKVEGl3vV4KOiwS3x1/" +
	"mLPu/YeVVhzYwhx9enq0WwOZy0kP06sv3kEGQ3m0b1HEQ9INAmwZU/+JT+z+mzbXWsCEsfeqmtFV0nKkV/wThXqviQoqAytn4uq5" +
	"e/r4t3uWJAFvDU5r4POYayCbM/LU3ju5D2htHv5vohfIFl2805cv9Re7mGk+1iQ3V4Yz3t5ZeN393sqECCXPlRvUNePH/oyHEuqg" +
	"f7i2PQaYOmeIzW6qm3KVUoGgZC6Dol6DrhjxVn/9PqmakzQc8FosZljCBmeOLsJjmwzu0wZj1rFU4s4ojMHZhev56BqP46ejVHMR" +
	"diilwhhRcXkgV533dpLnnvaEGVQH3ArDxsdu6oCGCwDG4+BiW0YEJVzyXkoJxoygx8TEkCZgs33JRvcvIVGH7oxtPeXGXals/vCG" +
	"zWr4sBrqqlKteTJM1Y9s4Oih3KwtwWSMx5Qy34kR1aefIrhjyLX+mLHephF23QV0rkGIFk4amk9Z/aVFwt+hAIV0hlT8X96+fqpK" +
	"pyCWUIdddxzugwub0RtIwWD13qSLuuSYLApJidRHH9f6+rEq/Jl7oR25HFP6qR94lSHCXaJ1BqDciwVQgXObRKcvlZgoJP7daVoR" +
	"b3ytCYv4kz7Ui+dGoBfwN+X3K1974TRN1oWg6vQGp4JBr8R7+WuLsYgSu/aFbqOSMJgVA6wLDWj2MDGbcbDymWII/D/X5Gc6EZtV" +
	"YWd5UypfGZHyjRsh6MNDiuVGiRWO3oXNuAs08yd7ZEbrR1NhPKZ+Xy1fy1mniCe4Owj2lzs942CBDhU+zZdt00e3nkfP90wZdveG" +
	"ZIhQChkpvyhahu5sPqLGdrZO1AAHyeutp5R6qaz9vcKf6TBdl6fCiD4y4/j+YtW6vVJ5TD91zNjOdnSCnEsLoHkFY0DxXST6R90s" +
	"gDEqzq0DlRzRSmR4fHmUDO5Llb3fUlUR46M0mx+yCqD+tfJNVNqrO8V+2URqVmNvK1Y3k7rI0etrk0RuiqF6gR15ryTXJuGPXMm2" +
	"KnVOPTl7v8N1xMy+reGQ+mrAJNDAXs3xpC5hlHyzGIR5msZk9mGOvUf81P3Qwtqsmfh+aPegpy9njO+ei0BYjikUplCV+47LDPGk" +
	"FnZs8G8LJhFikfmIDqBrehhicEX5uoTJQEcqvT6v+NWc8zFdxHqmP9cavWPzKBZ20v2Tah5C8dIBHgFGJeDtodij1yB7PMQZ7r3K" +
	"vMFiflflqoHF9wEmQuuq+cgV2re+XgVgVnrsin+03rLeZHxuLSKCUeuZm9eqFTGNi3/0FIHQ4HrqMBBHWr6EIIcyshR3uqq3fpMG" +
	"8ZSH86maleNDOUAQP28/obDjXvO7BpW4lug4uqr3e5jcH32w89oentslAgk1VWDo9mNtO5rpRHddiPwODcylEOht+tE2AJAYoczC" +
	"zZyR5wVsjXCsY7lmXkhnOWZGQjkH2Yk4PHYvAcBoOloqt73giUSdx5PYqncilqfoGtUA91u4SOzNaqiE+8EW/NAVhWnForW38e+A" +
	"SXQuAw4WdeOYr1l2GsCpXqKwtG+q5bDhoDIA/PRp10JLhieZEtMuRRaE60n8P/KHrCGpEg82UOycY1bZP5EsH5Uj+E5tTHQ8oJp3" +
	"Wdk/NPr6NwbfWM4aMnuslHtxeBFnBXGFfvSUePZ1ODwI8BGDrg6WInxtrjQdSa6RjPo7+gDt0OeI19CZsIZoKlj22Gejq2+0UHlY" +
	"ZP736HAB0V8ttgjrIj7JpQ0kVIKLh/G2xuZYVifP3M+lHSzHlSGzzX+nP0+tIZppciNI7D3mVJezm9Rq1hsa04U/22G/aMoy+wW8" +
	"aq2amaZBC3pbgkoOAy6eu/y24XuSkAhSi4CoxpPXVm5PAr/PRrwwRyIrE5yH7QMd3nuK5HiOaGdjuJ5K9SoduCIgpy0RlVIOgpoi" +
	"5PQp0f6I6Tu3NGaFzGi3O0F9dn8j9RzbzEGVS6qNx+ds/hDPwHUo4BiL7zuOacLR/J6KHkmDFxdpbXPS3GIms7bENWnE+wY9dMsU" +
	"qiodH85dCyWH8Rjo6vQtYaweT0bUIsy5I09aa/lt53sKexwkwMqCGjs0hus4XP5bVj+/Wuy8POJyER+pJW/v01wv1Q//5jR+Ro8z" +
	"kuFVuYTqen6ggGjgbHS1A43XlSPOsjYq9Ii+YZQTsUFk0wHr1OTmRpZj0wWfwnT/5Q7Ij8Tjlhzy9CC0m1LerGWUMyVOgMGObVTb" +
	"if25uyMFSE/35m8JuegfY8FyqldioNH/5HQdQ6yQg4mDldOMh+H6Qn36gGjTbkR8nzZSFODEfJx5QHsszfdq7OQoTeEa+Pi7+3cA" +
	"mLg3rlIYTYMwfn2ueCyXOhsCV8JoY6QGyNCaMeHGlMIUQBcywQIbfP6/PvadU/L45AGK37cH1kehJWABozT+ZZo17FDMcsWH/XkR" +
	"zsCFv/NTSlPrpC3w0lhqN/01uVWHXIgweQR+t4acx1Y3E7HsCgP3ZFAdF8XxTQm+Ox87EmVXmGpIWdHyb5mfsXr1b7ch4nbUnYix" +
	"zSp02Fe59oIY7XpqVADj27gD3YhyDhM9HgxZ/7pP5IU5wORflQ7+xOyff3u/cs06bC0cV4UlISuYtSh/4K3O7ZRIOAAnU7k0kp0D" +
	"Mc6k0mmgoK9800SVnw4mfmaWd1fROR91j1pun/BLwPFlh3VqkIXxnYm81+bH8/XPL20XgTsQdpK2ul6op87uR1OCoF6MpNEkGaQM" +
	"V1tcswrRKHY27XoMtzHAI6dnvgvOEg2wszaP9xhkJzIKQ5exRhVnvaFLVF5H9VhEd9Npc21PXU4pRfgWd+pGd02kctpa2UkW+Q7i" +
	"YlkYfF72gWel90qZ0MivuHk2M3hRUeHOldw/9ezZfLwLcxczqdAfCy74CVgLW2FMnVul/KJ2MNWk4irzsA1YPpZvVrOgxCzThPDA" +
	"2G/Fn096eJO0M8Cbmv7s4KoUJzR5sLCs047pOXopwRif87/Saj4jvmZjHfYAPlBGYTWkuTuzUqH8x4u+WhU+Zn4+RCnQ2V7Nbm7X" +
	"DaB7TeCWxcFjSrGbnc1QWlX+fiQ6Rfjm5uHYf6z+mR+f/1tHfm5VKe8C8whFXBl6iBHXCLzcvNmyA7C/iFXs/RysehQBhLz5FXVC" +
	"Vh2NLJiApYU4LLEbn9WdQZXQ2VElWrFl2krrW43OQfJxo9AzhQ9Vhj7GkrpOJgcIDOYG2RG3RwsDeituYJUDmdFaApmFxMQ/uB5a" +
	"U2x7IVfm5GTdXBIZD0cs3lqmpTD0ia4Uf18bpAR2KP5mhkb5y0t9Z/YFd54/Xncr0KgMk3PdPgXkNJW+31ly3AyfRWYeG1rVuDry" +
	"vRKrGANHeokAMUw52fU+QwwLrSp1EWtZjh9EHQHM8nX/+pzkLZWwdEa13V2Y458WR8xhuXMqrhXyBm0S/WdseZqIxhgLbUzulzVa" +
	"VE9xHmhO4G5wf9KfGmexsq2QVWPtEGMEM+O/SK1Yo6abGN9oDXGOaZtORqw3VDLziOHPHDuZ0L4RCc5ictNvY1KxfzipfYI++QN8" +
	"pn94N2Jv56kxI2gbdxrlrYRKkNPZH9z8F4o8787mOXAwPmjh2OuH1I4y9/EMi1z4Hoei9qqmKfiBzKxUm5PKIPAlaVDMlxG+UcyM" +
	"z/MvrUOuzG9UjgGNGO448KiqYfmZzTdEpMT01NY5zvJ/U3hDRZwYqgPbhY6gqcs8989TrDRki2LA4/KTtq3ZNMhFq2i/roh1oRrW" +
	"jneTfbJxOR88Aq95CReS/tk97/sTjCIf5fu7E9sLUU46wdqgAUXmhaLKiCsLy4G11TXjWdAkqt+xmm3bsDljcUSmXqGhdeFrF/X9" +
	"aWnm+/bKQLOuYjvoC6ofJoysQ9u35HrkDaQJB7WqX6jjlXmg0355GfTNxVLTnYgBWQ8tk0AF5pF/2+zOwBM0EHIrTkgaMpoiATj2" +
	"kSBnpViiCmYjjusHUBmOPHUHRf0TsPdAsjYjJ90OPa9vRnx0k+Ks1p7U0VDdR8WPyUiD0q8LA7twnA3pcqqULjTvj2npV6ipJ+J0" +
	"M0wLDihTKJbKVgbbKuEiCBpB3lcKYkqWqzjCG/3poOe/KcbUj+WIVjcsyzyMDjFzWvUhsC0ucspVXdRqYTMQKhWvb8kt6T/SmyL/" +
	"kEfRwcEwjsB96/XuVWXt3EIduG18BU+9HNRaJC6mdx+mzieQOr72E1R3q94dXGw0A8P3jOUc9hBkjcArPMxk4XHvLSmWabGb+KpQ" +
	"Xf60iHOOhgblZmkheH1S0Y2FnisQU8mJiOhp/YhQkBEQj0XPZPJ6/0ht8elxypYzcb2rqWAS8jt1QzV75ZjYYEUCTMdvtcMuVanz" +
	"WrXHtFmDXmtOkC2gdwBPPSnbt2avHPu65amehOUb3CVL6LD8Es5lfY2A/nttIVPfFO+k+SJeQGa7kQAVxNb3iIQGibU5xbFDf5QD" +
	"oEncLpkpwmG79crtMPN7iAJBBbaj0i/XzCLysh37FJU386VKqCZ6+LtJDvatbXjHp5RQti3RNXjr12UAUxpj2cSgtzeYX7ynzh3s" +
	"CFbXRv32lBGj5OH169r8rXiQ7Ze/s72594tUcN5NGf9YQqnxb5J3MVQpbG6VD4DRyImU15bmpCYngCdMdJNRA/f1QtukqjQ1DhWM" +
	"eqcrAH+kf9h3loas8X3TMIchcD+bnJPcSX8Q7N5U/5wF5pA/wcn/Gv9i9BYA"

// TestDF76XZVector: LZRC's stream is LZMA's (lc=3, lp=0, pb=2, no end
// marker). Both decoders rebuild xz's input exactly from xz's stream and then
// refuse its end marker (a distance LZRC does not define); the window holds
// the input when they stop.
func TestDF76XZVector(t *testing.T) {
	want := df76VectorInput()
	if got := sha256.Sum256(want); hex.EncodeToString(got[:]) != "9a8dd5acefa04792f1c8b95b980cb0608f79678cff6a189ee8e90d4fd798b8dc" {
		t.Fatalf("vector input changed: %x", got)
	}
	x, err := base64.StdEncoding.DecodeString(df76XZVector)
	if err != nil || len(x) < 14 || x[0] != 0x5d || x[13] != 0 || binary.LittleEndian.Uint64(x[5:13]) != ^uint64(0) {
		t.Fatalf("vector header: %v", err)
	}
	for name, dec := range map[string]func([]byte, int, []byte, *lzrcModel) error{"df76": lzrcDecode, "reference": lzrcDecodeRef} {
		var m lzrcModel
		m.reset()
		win := make([]byte, len(want))
		err := dec(win, 0, x[14:], &m)
		if err == nil || !bytes.Equal(win, want) {
			t.Fatalf("%s: err=%v, equal=%v", name, err, bytes.Equal(win, want))
		}
	}
}

// TestDF76RepeatScreen: blocks whose bytes look random to an order-0 count
// but repeat within the block are tried; random and once-compressed bytes
// are not.
func TestDF76RepeatScreen(t *testing.T) {
	r := mrand.New(mrand.NewSource(761))
	frags := make([][]byte, 12)
	for i := range frags {
		frags[i] = make([]byte, 300+r.Intn(2000))
		r.Read(frags[i])
	}
	var rep []byte
	for len(rep) < 64<<10 {
		rep = append(rep, frags[r.Intn(len(frags))]...)
	}
	rep = rep[:64<<10]
	rnd := make([]byte, 64<<10)
	r.Read(rnd)
	// random with a repeat that covers less than 1/16 of the block
	few := slices.Clone(rnd)
	copy(few[40000:], few[1000:1000+3000])
	if !lzrcWorthTrying(rep) || lzrcWorthTrying(rnd) || lzrcWorthTrying(few) {
		t.Fatalf("screen: repeats %v random %v few %v", lzrcWorthTrying(rep), lzrcWorthTrying(rnd), lzrcWorthTrying(few))
	}
	out, ok := newLZRCEncoder().encodeBlock(nil, rep, len(rep)-1)
	if !ok || len(out) > len(rep)*3/4 {
		t.Fatalf("repeated block: ok=%v %d bytes", ok, len(out))
	}
}

// FuzzDF76RoundTrip: any block, with or without a dictionary, codes within
// the limit or refuses, and a coded block decodes to itself.
func FuzzDF76RoundTrip(f *testing.F) {
	for _, v := range df76Inputs() {
		f.Add(v[:min(len(v), 4096)], false, uint16(0))
	}
	nd := newNativeDict([]byte(strings.Repeat(`{"id":00001,"bucket":"photos","size":37} `, 60)), nil)
	f.Fuzz(func(t *testing.T, data []byte, useDict bool, slack uint16) {
		if len(data) == 0 {
			return
		}
		e := newLZRCEncoder()
		var m lzrcModel
		m.reset()
		var pre []byte
		if useDict {
			e.setDict(nd.data, nd.model)
			m, pre = *nd.model, nd.data
		}
		limit := len(data) - 1 + int(slack)%64
		out, ok := e.encodeBlock(nil, data, limit)
		if !ok {
			return
		}
		if len(out) > limit {
			t.Fatalf("%d bytes over the limit %d", len(out), limit)
		}
		win := append(slices.Clone(pre), make([]byte, len(data))...)
		if err := lzrcDecode(win, len(pre), out, &m); err != nil || !bytes.Equal(win[len(pre):], data) {
			t.Fatalf("round trip: %v", err)
		}
	})
}

// TestDF76TwoStepParse: on records that differ from their neighbours in a
// byte, the parse takes LZMA's match + literal + rep0 paths, the operation
// accounting sees every coded operation, and the stream round trips.
func TestDF76TwoStepParse(t *testing.T) {
	data := df76Inputs()["records"]
	e := newLZRCEncoder()
	var st lzrcStats
	e.stats = &st
	out, ok := e.encodeBlock(nil, data, len(data)-1)
	if !ok {
		t.Fatal("not coded")
	}
	var m lzrcModel
	m.reset()
	win := make([]byte, len(data))
	if err := lzrcDecode(win, 0, out, &m); err != nil || !bytes.Equal(win, data) {
		t.Fatalf("round trip: %v", err)
	}
	covered := st.Lits + st.MatchedLits + st.Shorts + st.MatchLen + st.RepLen
	if covered != int64(len(data)) {
		t.Fatalf("accounted operations cover %d of %d bytes", covered, len(data))
	}
	tails := 0
	e2 := newLZRCEncoder()
	e2.restore(len(data))
	e2.win = append(append(e2.win[:0], data...), make([]byte, 8)...)
	e2.chain = make([]int32, len(e2.win))
	e2.reset()
	e2.opts = make([]lzrcOpt, lzrcSegment+lzrcMaxMatch+1)
	e2.updatePrices()
	n := e2.parse(0, len(data))
	for k := n; k > 0; k = int(e2.opts[k].prev) {
		if e2.opts[k].tail > 0 {
			tails++
		}
	}
	if tails == 0 {
		t.Fatal("no two-step operation chosen on one-byte-different records")
	}
}
