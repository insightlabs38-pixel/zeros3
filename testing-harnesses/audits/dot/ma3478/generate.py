from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func (e *lzrcEncoder) find('); j=s.index('\nfunc ',i+5); v=s[i:j]
p='cands := [2]int{c2, c3}'
q='e.insert(i)'
assert v.count(p)==v.count(q)==1
v=v.replace(p,'chainHead := c\n\t'+p)
v=v.replace(q,'''if ma3478ReuseFind.Load() {
		// No table is modified by the search. c may have advanced
		// through the chain, so write the original resolved head.
		e.chain[i] = int32(chainHead)
		v := int32(i + 1)
		if i >= e.dict { v += e.gen }
		e.head2[s2], e.head3[s3], e.head4[s4] = v, v, v
	} else {
		e.insert(i)
	}''')
b.write_text(s[:i]+'var ma3478ReuseFind atomic.Bool\n\n'+v+s[j:])
