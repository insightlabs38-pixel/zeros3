from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text()
s=s.replace("var authPrefetch = true","""var authPrefetch = os.Getenv("MA2791_PREFETCH") != "off"
var ma2791Prefetch = os.Getenv("MA2791_PREFETCH")
var ma2791PrefetchTrace = os.Getenv("MA2791_TRACE") == "1"
var ma2791Jobs atomic.Uint64""")
p=s.index("func (c *authCtx) prefetchPieces(")
q=s.index("\n}\n",p)+3
m=s[p:q]
o='''		p := q.pieces[i]
		lo :='''
n='''		p := q.pieces[i]
		// Keep the default worker path as the experiment's stock control.
		if ma2791Prefetch == "tiny-inline" && p.Len <= 256 {
			continue
		}
		lo :='''
assert m.count(o)==1
m=m.replace(o,n)
o='''		c.pf <- struct{}{}
		c.pfwg.Add(1)'''
n='''		c.pf <- struct{}{}
		if ma2791PrefetchTrace {
			ma2791Jobs.Add(1)
		}
		c.pfwg.Add(1)'''
assert m.count(o)==1
m=m.replace(o,n)
Path(dst).write_text(s[:p]+m+s[q:])
