#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index("func looseProof142(");j=s.index("\n// replacePacksTo",i)
x=s[i:j]
a='''	if owner != nil {
		if owner.looseProof == nil {
			owner.looseProof = make([]byte, 32<<10)
		}
		buf = owner.looseProof
	}'''
assert x.count(a)==1
x=x.replace(a,'''	if owner != nil && owner.looseProof != nil {
		buf = owner.looseProof
	}
	seenFull := false''')
a='''		if e != nil || n == 0 {
			return false
		}
'''
assert x.count(a)==1
x=x.replace(a,a+'''		if owner != nil && owner.looseProof == nil && n == len(buf) {
			if seenFull {
				owner.looseProof = make([]byte, 32<<10)
				buf = owner.looseProof
			}
			seenFull = true
		}
''')
Path(sys.argv[2]).write_text(s[:i]+x+s[j:])
