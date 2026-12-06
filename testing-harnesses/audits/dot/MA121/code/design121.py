#!/usr/bin/env python3
import pathlib, sys
s = pathlib.Path(sys.argv[1]).read_text()
modes = set(sys.argv[3].split(','))
def once(a, b):
    global s
    assert s.count(a) == 1, (a, s.count(a))
    s = s.replace(a,b)
if 'count' in modes:
    once('func repCLderiveMarksAt(c *repCLCtx) []byte {','func repCLderiveMarksAt(c *repCLCtx) []byte {\n\tmarks, _ := repCLderiveMarksCountAt(c)\n\treturn marks\n}\n\nfunc repCLderiveMarksCountAt(c *repCLCtx) ([]byte, int) {')
    once('var sigScratch [24]repCLSigSlot\n\tfor i, e := range h.Blobs {','var sigScratch [24]repCLSigSlot\n\trefs := 0\n\tfor i, e := range h.Blobs {')
    once('if !ok || conflict[i] {\n\t\t\tmarks[i] = repCLBlobOpaque\n\t\t}\n\t}\n\treturn marks\n}', '''if !ok || conflict[i] {
			marks[i] = repCLBlobOpaque
		} else if refs <= 2<<20 {
			// Keep the validated count, saturating above the encoder slot ceiling.
			refs += len(sl)
		}
	}
	return marks, refs
}''')
    once('func repCLcountCompactSlotsAt(f *repCLFile, d *repCLclrSource, blob []byte, es []repCLBlobEntry, marks []byte, bodies []repCLBodyInfo) (int, error) {','func repCLcountCompactSlotsAt(f *repCLFile, signatureRefs int, bodies []repCLBodyInfo) (int, error) {')
    a=s.index('\n\tif f.HasBlob {\n',s.index('func repCLcountCompactSlotsAt('))
    b=s.index('\n\treturn count, nil\n}', a)
    assert 'repCLCountSig' in s[a:b]
    s=s[:a]+'''
	if !add(signatureRefs) {
		return 0, repCLlimit("signature metadata")
	}
'''+s[b:]
    once('c.Marks = repCLderiveMarksAt(c)','marks, signatureRefs := repCLderiveMarksCountAt(c)\n\tc.Marks = marks')
    once('repCLcountCompactSlotsAt(f, data, c.blob, c.Blobs, c.Marks, bodies)','repCLcountCompactSlotsAt(f, signatureRefs, bodies)')
if 'mark' in modes:
    once('conflict := make([]bool, len(h.Blobs))','// A conflicting kind can never become marked again in this census.\n\tconst conflict = 0xff')
    once('''if marks[i] != repCLBlobOpaque && marks[i] != k {
					conflict[i] = true
				}
				marks[i] = k''','''if marks[i] == repCLBlobOpaque {
					marks[i] = k
				} else if marks[i] != k {
					marks[i] = conflict
				}''')
    once('''for i, e := range h.Blobs {
		if marks[i] == repCLBlobOpaque {
			continue
		}
		sl, _, ok := repCLparseSigInto''','''for i, e := range h.Blobs {
		if marks[i] == conflict {
			marks[i] = repCLBlobOpaque
		}
		if marks[i] == repCLBlobOpaque {
			continue
		}
		sl, _, ok := repCLparseSigInto''')
    once('if !ok || conflict[i] {','if !ok {')
if 'scratch' in modes or 'recycle' in modes:
    once('h := blob\n\tfor i, e := range es {\n\t\tif marks[i] == repCLBlobOpaque {','h := blob\n\tvar local [24]repCLSigSlot\n\tscratch := local[:0]\n\tfor i, e := range es {\n\t\tif marks[i] == repCLBlobOpaque {')
    # Only the physical encoder uses this scratch.
    a=s.index('func repCLcompactBlobSlotsAt(')
    b=s.index('func repCLcountCompactSlotsAt(',a)
    g=s[a:b]
    old, new = 'sl, ok := repCLParseSig(marks[i], h[e.DataOff:e.DataOff+e.Len], false)','sl, _, ok := repCLparseSigInto(marks[i], h[e.DataOff:e.DataOff+e.Len], false, false, scratch[:0])'
    assert g.count(old) == 1
    s=s[:a]+g.replace(old,new)+s[b:]
    if 'recycle' in modes:
        once('scratch[:0])\n\t\tif !ok {\n\t\t\tcontinue\n\t\t}\n\t\tfor _, s := range sl {','scratch[:0])\n\t\tif !ok {\n\t\t\tcontinue\n\t\t}\n\t\tif cap(sl) <= 128 {\n\t\t\tscratch = sl[:0]\n\t\t}\n\t\tfor _, s := range sl {')
if 'simple' in modes:
    once('func repCLparseSigInto(kind byte, b []byte, strict, countOnly bool, slots []repCLSigSlot) ([]repCLSigSlot, int, bool) {\n\ts :=', '''// repCLsimpleSig recognizes only complete primitive-only signatures. All other
// forms, including non-minimal compressed counts, retain the general parser.
func repCLsimpleSig(kind byte, b []byte) bool {
	primitive := func(e byte) bool {
		return e >= 0x02 && e <= 0x0e || e == 0x16 || e == 0x18 || e == 0x19 || e == 0x1c
	}
	switch kind {
	case repCLBlobType:
		return len(b) == 1 && primitive(b[0])
	case repCLBlobField:
		return len(b) == 2 && b[0] == 0x06 && primitive(b[1])
	case repCLBlobMethod:
		if len(b) < 3 || b[0]&0x0f > 5 || b[0]&0x10 != 0 || b[1] >= 0x80 ||
			int(b[1]) != len(b)-3 || b[2] != 0x01 && !primitive(b[2]) {
			return false
		}
		for _, e := range b[3:] {
			if !primitive(e) {
				return false
			}
		}
		return true
	}
	return false
}

func repCLparseSigInto(kind byte, b []byte, strict, countOnly bool, slots []repCLSigSlot) ([]repCLSigSlot, int, bool) {
	if repCLsimpleSig(kind, b) {
		return slots, 0, true
	}
	s :=''')
pathlib.Path(sys.argv[2]).write_text(s)
