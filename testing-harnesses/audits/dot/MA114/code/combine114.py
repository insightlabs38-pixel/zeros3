from pathlib import Path
import sys
mode,source,extra,dest=sys.argv[1:]
s=Path(source).read_text()
e=Path(extra).read_text()
def clip(x,a,b):
    i=x.index(a)
    return i,x.index(b,i)
def change(x,a,b):
    assert x.count(a)==1,(a,x.count(a))
    return x.replace(a,b)
if 'collect' in mode.split(','):
    a,b=clip(s,'func repCLcompactFindBodiesAt(', '// Port source: zeros3-z3/clrz3/helpers_at.go\nfunc repCLcompactBlobSlotsAt')
    c,d=clip(e,'func collect114Advanced(', 'func marks114Advanced(')
    s=s[:a]+e[c:d].replace('collect114Advanced','repCLcompactFindBodiesAt',1)+s[b:]
scratch='sig' in mode.split(',')
packed='packed' in mode.split(',')
if scratch or packed:
    a,b=clip(s,'func repCLderiveMarksAt(', '// Port source: zeros3-z3/clrz3/helpers_at.go\n// ValidateBodies')
    x=s[a:b]
    if scratch:
        x=change(x,'\tfor i, e := range h.Blobs {','''	// Each call's embedded reference coordinates are consumed immediately.
	var sigScratch [24]repCLSigSlot
	for i, e := range h.Blobs {''')
        x=change(x,'sl, ok := repCLParseSig(marks[i], h.Blob[e.DataOff:e.DataOff+e.Len], true)',
        'sl, _, ok := repCLparseSigInto(marks[i], h.Blob[e.DataOff:e.DataOff+e.Len], true, false, sigScratch[:0])')
    if packed:
        x=change(x,'\tconflict := make([]bool, len(h.Blobs))\n','\tconst conflict = byte(0x80) // not used by any signature kind\n')
        x=change(x,'''				if marks[i] != repCLBlobOpaque && marks[i] != k {
					conflict[i] = true
				}
				marks[i] = k''','''				old := marks[i] &^ conflict
				flag := marks[i] & conflict
				if old != repCLBlobOpaque && old != k {
					flag = conflict
				}
				marks[i] = k | flag''')
        x=change(x,'(marks[i], h.Blob[e.DataOff:e.DataOff+e.Len], true','(marks[i]&^conflict, h.Blob[e.DataOff:e.DataOff+e.Len], true')
        x=change(x,'if !ok || conflict[i] {','if !ok || marks[i]&conflict != 0 {')
    s=s[:a]+x+s[b:]
    if scratch:
        s=change(s,'''func repCLparseSigMode(kind byte, b []byte, strict, countOnly bool) ([]repCLSigSlot, int, bool) {
	s := &repCLsigp{b: b, strict: strict, countOnly: countOnly}''','''func repCLparseSigMode(kind byte, b []byte, strict, countOnly bool) ([]repCLSigSlot, int, bool) {
	return repCLparseSigInto(kind, b, strict, countOnly, nil)
}

func repCLparseSigInto(kind byte, b []byte, strict, countOnly bool, slots []repCLSigSlot) ([]repCLSigSlot, int, bool) {
	s := &repCLsigp{b: b, strict: strict, countOnly: countOnly, slots: slots}''')
Path(dest).write_text(s)
