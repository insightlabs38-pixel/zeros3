from pathlib import Path
import difflib
s=Path('/tmp/zs-base235/zeros3.go').read_text()
a=s.index('func (e *rgFeatEntry) encode()')
b=s.index('\nfunc rgSizeKey',a)
old=s[a:b]
Path('studies/2803/stock_oracle_test.go').write_text('package main\nimport("math")\n'+old.replace('func (e *rgFeatEntry) encode()', 'func (e *rgFeatEntry) legacy2803()',1).replace('func decodeRGFeatEntry(', 'func decodeRGFeatLegacy2803(',1))
x=old.replace('var w rgPW','w := rgPW{b: []byte(rgFeatFixedMagic)}',1)
x=x.replace('w.u(x)','w.b = binary.LittleEndian.AppendUint64(w.b, x)').replace('w.u(f.h)','w.b = binary.LittleEndian.AppendUint64(w.b, f.h)')
x=x.replace('r := rgPR{b: b}\n\te := &rgFeatEntry{}','''fixed := bytes.HasPrefix(b, []byte(rgFeatFixedMagic))
	minHash := 1
	if fixed {
		b = b[len(rgFeatFixedMagic):]
		minHash = 8
	}
	r := rgPR{b: b}
	e := &rgFeatEntry{}''',1)
x=x.replace('e.sk = make([]uint64, r.n(1))','e.sk = make([]uint64, r.n(minHash))')
x=x.replace('e.sk[k] = r.u()','e.sk[k] = r.featHash(fixed)')
x=x.replace('e.feats = make([]rsFeat, r.n(3))','e.feats = make([]rsFeat, r.n(minHash+2))')
x=x.replace('h := r.u()','h := r.featHash(fixed)')
x=x.replace('if n := r.n(1); n > 0 || e.hasSp','if n := r.n(minHash); n > 0 || e.hasSp')
x=x.replace('e.sparse[k] = r.u()','e.sparse[k] = r.featHash(fixed)')
helper=r'''// A valid legacy entry starts with a sketch count bounded by the entry's
// bytes. This prefix is the encoding of a count far above the cache cap,
// so a legacy decoder refuses it. Keep decoding old disposable entries.
const rgFeatFixedMagic = "\xff\xff\xff\xff\x0f"

func (r *rgPR) featHash(fixed bool) uint64 {
	if !fixed {
		return r.u()
	}
	if len(r.b) < 8 {
		r.bad, r.b = true, nil
		return 0
	}
	v := binary.LittleEndian.Uint64(r.b)
	r.b = r.b[8:]
	return v
}

'''
changed=s[:a]+helper+x+s[b:]
Path('studies/2803/native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),changed.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
t=Path('studies/2802/regression_test.go').read_text().replace('TestBacklogFeatureFramingPhysical2802','TestBacklogFeatureFramingNative2803')
# Actual engine emits new format; derive original framing independently.
oldline='f := fe.fixed2800()\n\t\tother, ok := decodeRGFeatFixed2800(f)'
newl='''legacy := fe.legacy2803()
		f := fe.encode()
		other, ok := decodeRGFeatEntry(legacy)
		if !bytes.HasPrefix(b, []byte(rgFeatFixedMagic)) {t.Fatal("native fixed marker absent")}
		if _,ok:=decodeRGFeatLegacy2803(f);ok{t.Fatal("legacy reader accepted new distinct framing")}'''
assert oldline in t;t=t.replace(oldline,newl,1)
t=t.replace('rows = append(rows, row{k, b, f, fe})\n\t\toldBytes += len(b)','rows = append(rows, row{k, legacy, f, fe})\n\t\toldBytes += len(legacy)',1)
t=t.replace('got, ok = decodeRGFeatFixed2800(b)','got, ok = decodeRGFeatEntry(b)').replace('got, ok = decodeRGFeatEntry(b)\n\t\t\t\t} else {\n\t\t\t\t\tgot, ok = decodeRGFeatEntry(b)','got, ok = decodeRGFeatEntry(b)\n\t\t\t\t} else {\n\t\t\t\t\tgot, ok = decodeRGFeatEntry(b)')
old_decode = """var got *rgFeatEntry
				var ok bool
				if fixed {
					got, ok = decodeRGFeatEntry(b)
				} else {
					got, ok = decodeRGFeatEntry(b)
				}"""
assert old_decode in t
t=t.replace(old_decode,"got, ok := decodeRGFeatEntry(b)",1)
Path('studies/2803/regression_test.go').write_text(t)
