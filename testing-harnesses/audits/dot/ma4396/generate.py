from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func (s *Store) remoteCleanSelect(');j=s.index('\n}',i)+3
f=s[i:j]
stock=f.replace('remoteCleanSelect(', 'ma4396RemoteCleanStock(').replace('now := time.Now()', 'now := ma4396Now').replace('os.Stat(p.path)', 'ma4396Stat(p.path)')
k=f.index('\n\t\tage :=');l=f.index('\n\t}',k)
f=f[:k]+f[l:]
f=f.replace('age        time.Duration\n','').replace(', age: -1','').replace('now := time.Now()', 'now := ma4396Now')
old='cl := c.clean(o.size, o.live, o.age)'
assert f.count(old)==1
f=f.replace(old,'''cl := c.clean(o.size, o.live, 0)
		if !cl && c.clean(o.size, o.live, time.Duration(1<<63-1)) {
			age := time.Duration(1<<63-1)
			for _, m := range o.members {
				a := time.Duration(0)
				if fi, err := ma4396Stat(st.packs[m].path); err == nil {
					a = max(now.Sub(fi.ModTime()), 0)
				}
				age = min(age,a)
				if !c.clean(o.size,o.live,age) { break }
			}
			cl = c.clean(o.size,o.live,age)
		}''')
b.write_text(s[:i]+f+'\n\n'+stock+s[j:])
