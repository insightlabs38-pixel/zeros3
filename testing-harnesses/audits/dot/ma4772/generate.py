from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (c *packFDCache) put(d *packFD)')
z=s.index('\n// dropLocked',a)
t=s[a:z]
old='\td.refs--\n\tcloseIt := d.dead.Load() && d.refs == 0\n'
assert t.count(old)==1
t=t.replace(old,'''	d.refs--
	// All entries can be busy during a burst. Free the surplus
	// when it becomes idle, even if no further cache miss arrives.
	if !d.dead.Load() && d.refs == 0 && len(c.m) > c.max {
		delete(c.m, d.path)
		c.unlink(d)
		d.dead.Store(true)
	}
	closeIt := d.dead.Load() && d.refs == 0
''')
Path(sys.argv[2]).write_text(s[:a]+t+s[z:])
