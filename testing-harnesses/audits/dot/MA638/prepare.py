from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
i=s.index('func (c *remoteDiskCache) reconcileAll()')
s=s[:i] + '''var profileReconcile638 func(time.Duration, int, int)

'''+s[i:]
a=s.index('func (c *remoteDiskCache) reconcileAll()')
b=s.index('func (c *remoteDiskCache) receipt',a)
x=s[a:b]
assert x.count('	for name, f := range c.files {')==1
s=s[:a]+x.replace('	for name, f := range c.files {','''	var start time.Time
	dirty := 0
	if profileReconcile638 != nil {
		start=time.Now()
	}
	for name, f := range c.files {
		if f.dirty>0 || f.inflight>0 {dirty++}''').replace('	}\n}\n','''	}
	if profileReconcile638 != nil {
		profileReconcile638(time.Since(start),len(c.files),dirty)
	}
}
''')+s[b:]
Path(argv[2]).write_text(s)
