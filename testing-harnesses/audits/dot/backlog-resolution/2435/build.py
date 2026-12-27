from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text();a=s.index('type protFixView struct');b=s.index('// protReplace publishes',a);f=s[a:b]
old='''			if v.buf == nil {
				v.buf = make([]byte, g.slice)
			}
			b := v.buf[:hi-lo]
			_, err := v.f.ReadAt(b, base)
			if err == nil && sha256.Sum256(b) == v.r.sums[j][at[1]] {
				v.good[at] = true
				n += copy(p[n:n+int(k)], b[pos-base:])
				continue
			}'''
new='''			// A whole unexamined slice can be read and verified directly into
			// the caller's buffer. Partial windows keep the original scratch.
			direct := pos==base && k==hi-lo
			b := p[n:n+int(k)]
			if !direct {
				if v.buf==nil {v.buf=make([]byte,g.slice)}
				b=v.buf[:hi-lo]
			}
			_, err := v.f.ReadAt(b, base)
			if err == nil && sha256.Sum256(b) == v.r.sums[j][at[1]] {
				v.good[at] = true
				if direct {n+=int(k)} else {n += copy(p[n:n+int(k)], b[pos-base:])}
				continue
			}'''
assert f.count(old)==1
c=s.index('func protMendInPlace(');e=s.index('\ntype protFixView struct',c)
m=s[c:e]
oracle='package main\nimport ("crypto/sha256";"encoding/hex";"errors";"fmt";"io";"os";"cmp";"slices";"maps")\n'+m.replace('protMendInPlace(', 'stockProtMendInPlace2435(',1).replace('protFixView','stockProtFixView2435')+'\n'+f.replace('protFixView','stockProtFixView2435')
Path(sys.argv[2]).write_text(s[:a]+f.replace(old,new)+s[b:])
Path(sys.argv[3]).write_text(oracle)
