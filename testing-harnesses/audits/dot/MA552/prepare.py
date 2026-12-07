#!/usr/bin/env python3
from pathlib import Path
import difflib,sys
p=Path(sys.argv[1])
a=p.read_text()
b=a.replace('shortFixedValues bool // bounded partial-read page capacity hint','shortFixedValues bool // enable bounded partial-read page value shortcuts')
where='// Port source: zeros3-z3/parquetz3/decode.go\n// dictOf returns'
method='''// A PLAIN BYTE_ARRAY page emits the canonical record bytes verbatim. Keep
// the validating cursor and the page bound, but do not gather unused offsets.
func (d *repPQdecoder) readPlainByteArray(cs *repPQcolState, k int) ([]byte, error) {
	var buf []byte
	for range k {
		rec, _, err := cs.v.next()
		if errors.Is(err, io.EOF) {
			return nil, repPQrecipeErr("the value stream ends before the page does")
		}
		if err != nil {
			return nil, err
		}
		if int64(len(buf))+int64(len(rec)) > d.lim.MaxPage {
			return nil, repPQlimitErr("canonical page bytes")
		}
		buf = append(buf, rec...)
	}
	cs.vnext += uint64(k)
	return buf, nil
}

'''
assert b.count(where)==1
b=b.replace(where,method+where)
old='''		if pc.vals, err = d.readValuesForPage(cs, pc.present, s.Comp); err != nil {
			return nil, err
		}
		var ok1, ok2 bool
		levels, ok1 = repPQencodeLevels(pg, cs.spec, pc.defs, s.Lay)
		values, ok2 = repPQencodeValues(pg, cs.spec, dd, &pc, s.Lay)
'''
new='''		plainBytes := d.shortFixedValues && s.Comp == repPQCompNone && pg.Enc == repPQEncPlain && cs.spec.Phys == repPQTByteArr
		if plainBytes {
			values, err = d.readPlainByteArray(cs, pc.present)
		} else {
			pc.vals, err = d.readValuesForPage(cs, pc.present, s.Comp)
		}
		if err != nil {
			return nil, err
		}
		levels, ok1 := repPQencodeLevels(pg, cs.spec, pc.defs, s.Lay)
		ok2 := true
		if !plainBytes {
			values, ok2 = repPQencodeValues(pg, cs.spec, dd, &pc, s.Lay)
		}
'''
# levels is declared in pagePrep and read after the conditional.
new=new.replace('levels, ok1 :=','var ok1 bool\n\t\tlevels, ok1 =')
assert b.count(old)==1
b=b.replace(old,new)
sys.stdout.writelines(difflib.unified_diff(a.splitlines(keepends=True),b.splitlines(keepends=True),fromfile="a/zeros3.go",tofile="b/zeros3.go"))
