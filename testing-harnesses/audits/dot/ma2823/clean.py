#!/usr/bin/env python3
from pathlib import Path
import sys
dst,test,owner,diagnostic,testbase=sys.argv[1:]
o=Path(owner).read_text()
d=Path(diagnostic).read_text()
start=d.index('func (cc *coldCarry) families(')
end=d.index('\nvar ma2821Families',start)
f=d[start:end]
flag='''	if !ma2821Families {
		return cc.ma2821FamilyCopies(g,min,minStored)
	}
'''
assert f.count(flag)==1
f=f.replace(flag,'')
f=f.replace('	indices:=make(map[familyKey]int)', '''	// The map resolves a key into an encounter-ordered totals row.
	// An out value of -1 identifies absent source records; zero is residual.
	indices:=make(map[familyKey]int)''')
f=f.replace('	if qualified==0 {return [][]compactCandidate{g}}','''	if qualified==0 {
		// Planning and staging only read these existing candidate rows.
		return [][]compactCandidate{g}
	}''')
a=o.index('func (cc *coldCarry) families(')
b=o.index('\n}\n',a)+3
Path(dst).write_text(o[:a]+f+o[b:])
oracle=o[a:b].replace('families(', 'ma2821FamilyCopies(',1)
testbase=Path(testbase).read_text()
testbase=testbase[:testbase.index('func TestMA2821FamilyCosts(')].replace('\n\t"os"','').replace('\n\t"runtime"','')
Path(test).write_text(testbase+oracle+'\n')
