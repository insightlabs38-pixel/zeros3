#!/usr/bin/env python3
from pathlib import Path
import sys
a,b=sys.argv[1:]
s=Path(a).read_text()
o='seen        map[[32]byte]struct{}'
assert s.count(o)==1
s=s.replace(o,o+'\n\tseenPeak    int // maximum exact keys inserted in the retained map',1)
i=s.index('func (d *packDigestSet) check(')
j=s.index('\n}\n',i)+3
f=s[i:j]
o='''	if d.seen == nil {
		d.seen = make(map[[32]byte]struct{}, 2*d.hits)
	}
	defer clear(d.seen)'''
n='''	// A small pack per worker need not clear a map left much larger by
	// an earlier wide index. Keep reuse for ordinary and wider scans.
	if n <= 512 && d.seenPeak >= 256 && 16*d.hits < d.seenPeak {
		d.seen, d.seenPeak = nil, 0
	}
	if d.seen == nil {
		d.seen = make(map[[32]byte]struct{}, 2*d.hits)
	}
	defer d.clearSeen()'''
assert f.count(o)==1
s=s[:i]+f.replace(o,n)+'''

func (d *packDigestSet) clearSeen() {
	d.seenPeak = max(d.seenPeak, len(d.seen))
	clear(d.seen)
}
'''+s[j:]
Path(b).write_text(s)
