from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text()
a=s.index('func (c *authCtx) prefetchPieces(')
b=s.index('\n}\n',a)+3
f=s[a:b]
o='''		p := q.pieces[i]
		lo :='''
n='''		p := q.pieces[i]
		// Read very small pieces on demand rather than starting a worker for each.
		if p.Len <= 256 {
			continue
		}
		lo :='''
assert f.count(o)==1
Path(dst).write_text(s[:a]+f.replace(o,n)+s[b:])
