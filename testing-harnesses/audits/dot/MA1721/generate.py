from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) probeReconFamily(');b=s.index('// isHeader reports',a)
q=s[a:b]
o='	for _, r := range fam {'
assert q.count(o)==2
i=q.rindex(o)
q=q[:i]+'''	var overlay map[[32]byte]*authRecord
	if ma1721Reuse==2{
		overlay=make(map[[32]byte]*authRecord,len(fam))
		for _,r:=range fam{overlay[r.SHA]=r}
	}
'''+q[i:]
o='			ctx := s.newAuthCtx()'
assert q.count(o)==1
q=q.replace(o,o+'''
			// Test only: caller owns a sealed, unchanged fixture.
			if ma1721Reuse==1{ctx.topRec=r}else if ma1721Reuse==2{ctx.overlay=overlay}''')
p.write_text(s[:a]+'var ma1721Reuse int\n\n'+q+s[b:])
