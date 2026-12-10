from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
a=s.index('func (z *zsSeek) enter(');b=s.index('// windowStart',a);z=s[a:b]
needle='lo := sg.plain\n\tfor j'
assert z.count(needle)==1
z=z.replace(needle,'lo, span := sg.plain, int64(0)\n\tfor j').replace('\t\t\tspan := int64(0)\n','')
old='''	if rf.model != nil && sg.plain > fplain {
		wb, err := pw.at(lo, sg.plain)
		if err != nil {
			return nil, err
		}
		rf.hist.buf = append([]byte(nil), wb...)
	}'''
new='''	if rf.model != nil {
		var wb []byte
		if sg.plain > fplain {
			var err error
			wb, err = pw.at(lo, sg.plain)
			if err != nil {
				return nil, err
			}
		}
		// Short verified reads can own the seed and space for all later
		// appended plaintext in one allocation, without borrowing from pw.
		if span > int64(len(wb)) && span <= 1<<20 {
			rf.hist.buf = make([]byte, len(wb), int(span))
			copy(rf.hist.buf, wb)
		} else {
			rf.hist.buf = append([]byte(nil), wb...)
		}
	}'''
assert z.count(old)==1;z=z.replace(old,new)
p.unlink();p.write_text(s[:a]+z+s[b:])
