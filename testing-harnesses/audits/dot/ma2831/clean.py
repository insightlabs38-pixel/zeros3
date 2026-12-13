#!/usr/bin/env python3
from pathlib import Path
import sys
a,b=sys.argv[1:]
s=Path(a).read_text()
lo=s.index('func (s *Store) maintSwap(')
hi=s.index('\n}\n',lo)+3
f=s[lo:hi]
o='''	s.packSt.Store(st.withoutPacks(idx))
	s.packMu.Unlock()'''
n='''	// No ordinals changed. Preserve a clean snapshot instead of installing
	// an allocated, all-zero retirement bitmap.
	if len(idx) > 0 {
		s.packSt.Store(st.withoutPacks(idx))
	}
	s.packMu.Unlock()'''
assert f.count(o)==1
Path(b).write_text(s[:lo]+f.replace(o,n)+s[hi:])
