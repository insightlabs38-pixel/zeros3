from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (d *authDeltaBody) dict(')
b=s.index('func (d *authDeltaBody) ReadAt(',a)
r=s[a:b]
q='''	var out []byte
	for _, s := range segs {
		at := len(out)
		out = append(out, make([]byte, s.n)...)
		if n, err := d.bases[s.base].ReadAt(out[at:], s.off); int64(n) != s.n {'''
assert r.count(q)==1
r=r.replace(q,'''	// The parsed descriptor bounds all segments together to xdDictMax.
	// Reserve once so disjoint ranges do not copy the filled prefix.
	var out []byte
	var total int64
	for _, s := range segs {
		total += s.n
	}
	if total != 0 {
		out = make([]byte, total)
	}
	var at int64
	for _, s := range segs {
		if n, err := d.bases[s.base].ReadAt(out[at:at+s.n:at+s.n], s.off); int64(n) != s.n {''')
q='''			return nil, err
		}
	}
	d.c.st.dicts'''
assert r.count(q)==1
r=r.replace(q,'''			return nil, err
		}
		at += s.n
	}
	d.c.st.dicts''')
p.write_text(s[:a]+r+s[b:])
