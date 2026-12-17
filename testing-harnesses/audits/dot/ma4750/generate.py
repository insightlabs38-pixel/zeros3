"""Patch only the final release when the cache is temporarily oversized."""
import sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
a=s.index('func (c *packFDCache) put(d *packFD)')
z=s.index('\n// dropLocked',a)
t=s[a:z]
key='\td.refs--\n\tcloseIt := d.dead && d.refs == 0\n'
assert t.count(key)==1
t=t.replace(key,'''	d.refs--
	// An all-busy burst can temporarily exceed the cache limit.
	// Shrink as readers leave rather than waiting for another miss.
	// Active borrowers keep their descriptors; close outside the lock.
	if !d.dead && d.refs == 0 && len(c.m) > c.max {
		delete(c.m, d.path)
		c.unlink(d)
		d.dead = true
	}
	closeIt := d.dead && d.refs == 0
''')
Path(sys.argv[2]).write_text(s[:a]+t+s[z:])
