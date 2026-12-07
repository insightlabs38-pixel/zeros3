#!/usr/bin/env python3
"""Fixed-width group-local copy; preserve the generic reader and all group fetches."""
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
start=s.index('// dictOf returns the dictionary governing a data page')
mark=s.rindex('// Port source: ',0,start)
bulk='''// readPlainFixedGroupValues copies whole fixed-width records from the group
// already fetched by next. Only pagePrep's bounded PLAIN nonboolean path
// calls this, with the matching fixed-width value cursor and a valid cap.
func (d *repPQdecoder) readPlainFixedGroupValues(cs *repPQcolState, k, width int) (repPQrecs, error) {
	r := repPQrecs{fixed: width}
	v := cs.v
	for r.n < k {
		rec, _, err := v.next()
		if errors.Is(err, io.EOF) {
			return r, repPQrecipeErr("the value stream ends before the page does")
		}
		if err != nil {
			return r, err
		}
		if len(rec) != width {
			return r, repPQrecipeErr("record of a group is cut short")
		}
		if r.n == 0 {
			r.buf = make([]byte, 0, k*width)
		}
		r.buf = append(r.buf, rec...)
		r.n++
		// Leave a partial tail for next to report iff this page needs
		// another record, exactly as in the scalar reader.
		n := min(k-r.n, (len(v.grp)-v.gp)/width)
		end := v.gp + n*width
		r.buf = append(r.buf, v.grp[v.gp:end]...)
		v.gp = end
		r.n += n
	}
	cs.vnext += uint64(k)
	return r, nil
}

'''
s=s[:mark]+bulk+s[mark:]
old='''		if pc.vals, err = d.readValuesForPage(cs, pc.present, s.Comp); err != nil {
			return nil, err
		}'''
new='''		width := 0
		if d.shortFixedValues && s.Comp == repPQCompNone && pg.Enc == repPQEncPlain && cs.spec.Phys != repPQTBoolean {
			width = cs.spec.width()
		}
		if width > 0 && pc.present >= 16 && pc.present <= (64<<10)/width && int64(pc.present*width) <= d.lim.MaxPage {
			pc.vals, err = d.readPlainFixedGroupValues(cs, pc.present, width)
		} else {
			pc.vals, err = d.readValuesForPage(cs, pc.present, s.Comp)
		}
		if err != nil {
			return nil, err
		}'''
assert s.count(old)==1
s=s.replace(old,new)
p.write_text(s)
