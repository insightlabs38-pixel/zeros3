from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
start='func zipReadRange(c *repCall,'
assert s.count(start)==1
s=s.replace(start,'var ma3694BoundStored bool\n\n'+start,1)
x='''		last := &segs[j-1]
		plain = &zipAhead{ra: body, size: last.plain + last.plainLen} // never past what the range replays'''
assert s.count(x)==1
s=s.replace(x,'''		last := &segs[j-1]
		plainEnd:=last.plain+last.plainLen
		if ma3694BoundStored&&last.kind==zipSegStored&&end<last.out+last.outLen{
			// STORED is one-to-one, unlike decoded DEFLATE plaintext.
			plainEnd=last.plain+end-last.out
		}
		plain = &zipAhead{ra: body, size: plainEnd}''')
b.write_text(s)
