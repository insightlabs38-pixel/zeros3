#!/usr/bin/env python3
"""Independent MA34 exact initialization/length alternatives."""
import hashlib,sys
from pathlib import Path

source, mode, dest=sys.argv[1:]
b=Path(source).read_bytes()
assert hashlib.sha256(b).hexdigest()=='24a0756aa5f1af7bba90a06d34e568363ca84052a280a5da12542ac1ceabdad1'
s=b.decode()
opts=set(mode.split('+'))
assert opts <= {'stock','lut','seed','slot','header','link','unitwire'}
def sub(a,b,expect=1):
    global s
    found=s.count(a)
    assert found==expect,(found,a)
    s=s.replace(a,b)
if 'lut' in opts:
    sub('''func repIRlengthCode(l int) (sym int, extra uint32) {
	lo, hi := 0, 28''','''// The table is derived from the stock canonical calculation at startup.
// In particular, length 258 keeps symbol 285 rather than normalizing the
// alternate original token spelling at the parser boundary.
var repIRcanonicalLengths = func() (out [259]uint16) {
	for l := 3; l < len(out); l++ {
		sym, extra := repIRlengthCodeSlow(l)
		out[l] = uint16((sym-257)<<5) | uint16(extra)
	}
	return
}()

func repIRlengthCode(l int) (sym int, extra uint32) {
	if l >= 3 && l < len(repIRcanonicalLengths) {
		e := repIRcanonicalLengths[l]
		return 257 + int(e>>5), uint32(e & 31)
	}
	return repIRlengthCodeSlow(l)
}

func repIRlengthCodeSlow(l int) (sym int, extra uint32) {
	lo, hi := 0, 28''')
if 'seed' in opts or 'slot' in opts:
    sub('''func repIRnewPredModel(p *repIRProfile) *repIRpredModel {
	m := &repIRpredModel{esc: repIRnewE2()}
	for a''','''var repIRpredictorPrior = repIRbuildPredictorPrior()
var repIRescapePrior = *repIRnewE2()

func repIRnewPredModel(_ *repIRProfile) *repIRpredModel {
	m, esc := repIRpredictorPrior, repIRescapePrior
	m.esc = &esc
	return &m
}

func repIRbuildPredictorPrior() repIRpredModel {
	var m repIRpredModel
	for a''')
if 'slot' in opts:
    sub('''	dense     *repIRdenseChain
}''','''	dense     *repIRdenseChain
	pred      repIRpredModel
	esc       repIRe2model
}''')
    sub('''	w.plain, w.prof = nil, nil
	if w.dense''','''	w.plain, w.prof, w.pred.esc = nil, nil, nil
	if w.dense''')
    sub('''func (p *repIRpredictor) newState(start, plainLen int) (*repIRwindow, *repIRpredModel) {
	return repIRnewWindow(p.plain, start, plainLen, p.prof), repIRnewPredModel(p.prof)
}''','''// The mutable models are owned by the acquired unit window for exactly
// the same lifetime as its hash state. Restore both complete priors before
// any token decision; no other unit can observe this slot.
func (w *repIRwindow) resetPred() *repIRpredModel {
	w.pred, w.esc = repIRpredictorPrior, repIRescapePrior
	w.pred.esc = &w.esc
	return &w.pred
}

func (p *repIRpredictor) newState(start, plainLen int) (*repIRwindow, *repIRpredModel) {
	w := repIRnewWindow(p.plain, start, plainLen, p.prof)
	return w, w.resetPred()
}''')
    sub('''	w, m := repIRnewWindowMode(p.plain, start, plainLen, p.prof, buckets), repIRnewPredModel(p.prof)
	defer w.release()''','''	w := repIRnewWindowMode(p.plain, start, plainLen, p.prof, buckets)
	defer w.release()
	m := w.resetPred()''')
if 'header' in opts:
    sub('dst = append(dst, repIRdynHeaderBits(m)...)','dst = repIRappendDynHeaderBits(dst, m)')
    sub('''func repIRdynHeaderBits(m *repIRBlockMeta) []byte {
	var w repIRbitw''','''func repIRdynHeaderBits(m *repIRBlockMeta) []byte {
	return repIRappendDynHeaderBits(nil, m)
}

func repIRappendDynHeaderBits(dst []byte, m *repIRBlockMeta) []byte {
	w := repIRbitw{out: dst}''')
    sub('''	for i := int(n) - 1; i >= 0; i-- {
		w.put(uint32(code>>uint(i))&1, 1)
	}
}''','''	if n <= 16 {
		// put consumes low bits first; reverse the selected canonical
		// code so the unchanged MSB-first code is emitted in one call.
		w.put(uint32(bits.Reverse16(code)>>(16-n)), uint(n))
		return
	}
	for i := int(n) - 1; i >= 0; i-- {
		w.put(uint32(code>>uint(i))&1, 1)
	}
}''')
    sub('''func repIRcanonCodes(lens []uint8) (codes []uint16) {
	var count''','''func repIRcanonCodes(lens []uint8) []uint16 {
	codes := make([]uint16, len(lens))
	repIRcanonCodesTo(lens, codes)
	return codes
}

func repIRcanonCodesTo(lens []uint8, codes []uint16) {
	var count''')
    sub('''	codes = make([]uint16, len(lens))
	for s, l := range lens''','''	for s, l := range lens''')
    sub('''			codes[s] = uint16(next[l])
			next[l]++
		}
	}
	return
}''','''			codes[s] = uint16(next[l])
			next[l]++
		}
	}
}''')
    sub('''	codes := repIRcanonCodes(m.CLLens[:])
	for _, cs''','''	var codes [19]uint16
	repIRcanonCodesTo(m.CLLens[:], codes[:])
	for _, cs''')
if 'link' in opts:
    sub('''			if d <= 0 || d > 32768 {
				break
			}
			if frontier''','''			if d <= 0 || d > 32768 {
				break
			}
			// Begin the independent previous-link load before looking at
			// the source byte. The old rank/termination decisions below
			// still own the cursor, including an early nice-match exit.
			nq := int(prev[qa&32767])
			if frontier''')
    sub('''			nq := int(prev[qa&32767])
			if nq >= q { // stale link''','''			if nq >= q { // stale link''')
if 'unitwire' in opts:
    sub('''	return append([]byte{byte(repIRPred) | p.prof.ID<<4}, e.finish()...), nil''','''	// finish excludes one leading range-coder byte and trims only the
	// tail. Reuse that already-owned leading byte for the unit prefix:
	// no extra allocation or copy of the finished predictive unit.
	payload := e.finish()
	out := e.out[:len(payload)+1]
	out[0] = byte(repIRPred) | p.prof.ID<<4
	return out, nil''')
Path(dest).write_text(s)
