from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
a='var concurrentReceipts660 bool'
assert s.count(a)==1
s=s.replace(a,a+'\nvar justEnough662 bool')
a='''	if c.used+c.pending660 > c.limit-reserve {
		c.evictTo(name, min(c.limit*9/10, c.limit-reserve-c.pending660))
	}'''
b='''	if c.used+c.pending660 > c.limit-reserve {
		target := c.limit-reserve-c.pending660
		if !justEnough662 {
			target=min(c.limit*9/10,target)
		}
		c.evictTo(name,target)
	}'''
assert s.count(a)==1
Path(argv[2]).write_text(s.replace(a,b))
