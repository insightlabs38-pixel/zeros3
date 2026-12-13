from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (r *remoteStore) prefetch(');b=s.index('\n}\n',a)+3
f=s[a:b]
x='''r.stats.PrefetchPages.Add(int64(len(owned)))
		e := r.fills.start()'''
assert f.count(x)==1
f=f.replace(x,'''r.stats.PrefetchPages.Add(int64(len(owned)))
		if len(owned) == 0 {
			r.ahead.Add(-bytes)
			continue
		}
		e := r.fills.start()''')
x='''if len(owned) > 0 {
				r.fill(remoteBackgroundCtx, key, size, pages, owned, first)
			}'''
assert f.count(x)==1
f=f.replace(x,'r.fill(remoteBackgroundCtx, key, size, pages, owned, first)')
p.write_text(s[:a]+f+s[b:])
