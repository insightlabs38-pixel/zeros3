from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
i=s.index('type repPQdecoder struct {')
j=s.index('\n}',i)
s=s[:j]+'\n\tshortFixedValues bool // bounded partial-read page capacity hint'+s[j:]
old='''	d := repPQnewDecoder(rec, get, lim, sparse)
	// Pages whose compression'''
new='''	d := repPQnewDecoder(rec, get, lim, sparse)
	d.shortFixedValues = n <= 8<<10 && n < rec.Size
	// Pages whose compression'''
assert s.count(old)==1
s=s.replace(old,new)
old='''		r.add(rec)
	}
	cs.vnext += uint64(k)'''
new='''		// The verified first record supplies the width before allocating.
		// Fixed small pages know their exact count; do not grow repeatedly.
		// Keep ordinary dense reads and variable/big values on the old path.
		if i == 0 && d.shortFixedValues && r.fixed > 0 && len(rec) == r.fixed && k >= 16 && k <= (64<<10)/r.fixed && int64(k*r.fixed) <= d.lim.MaxPage {
			r.buf = make([]byte, 0, k*r.fixed)
		}
		r.add(rec)
	}
	cs.vnext += uint64(k)'''
assert s.count(old)==1
s=s.replace(old,new)
s=s.replace('func (d *repPQdecoder) readValues(cs *repPQcolState, k int)', '''func (d *repPQdecoder) readValues(cs *repPQcolState, k int) (repPQrecs, error) {
	return d.readValuesForPage(cs, k, repPQCompNone)
}

func (d *repPQdecoder) readValuesForPage(cs *repPQcolState, k int, comp uint8)''')
s=s.replace('d.readValues(cs, pc.present)', 'd.readValuesForPage(cs, pc.present, s.Comp)')
s=s.replace('i == 0 && d.shortFixedValues && r.fixed > 0', 'i == 0 && d.shortFixedValues && comp == repPQCompNone && r.fixed > 0')
p.write_text(s)
