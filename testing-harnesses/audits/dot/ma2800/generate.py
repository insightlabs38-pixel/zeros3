from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text()
a=s.index('func (c *authCtx) prefetchPieces(')
b=s.index('\n}\n',a)+3
f=s[a:b]
f=f.replace('''	var budget int64
	for i :=''','''	// Keep normal prefetch when a registered remote pack can make even
	// tiny records expensive to fetch. This is a conservative process-wide gate.
	tinyOnDemand := remoteBodyCount.Load() == 0
	var budget int64
	for i :=''')
f=f.replace('''		p := q.pieces[i]
		lo :=''','''		p := q.pieces[i]
		if tinyOnDemand && p.Len <= 256 {
			continue
		}
		lo :=''')
assert f.count("tinyOnDemand")==2
Path(dst).write_text(s[:a]+f+s[b:])
