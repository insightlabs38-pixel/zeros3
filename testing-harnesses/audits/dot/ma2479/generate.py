from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (r *remoteStore) prefetch(');b=s.index('\n}\n',a)+3
f=s[a:b]
old='r.stats.PrefetchPages.Add(int64(len(owned)))\n\t\te := r.fills.start()'
assert f.count(old)==1
f=f.replace(old,'''r.stats.PrefetchPages.Add(int64(len(owned)))
		if ma2479Inline && len(owned)==0 {
			r.ahead.Add(-bytes)
			ma2479Skipped.Add(1)
			continue
		}
		e := r.fills.start()''')
p.write_text(s[:a]+'var ma2479Inline bool\nvar ma2479Skipped atomic.Uint64\n\n'+f+s[b:])
