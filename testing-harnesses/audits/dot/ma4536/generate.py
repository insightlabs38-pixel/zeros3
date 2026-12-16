from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
x='''	c.order = append(c.order, k)
	c.evictLocked()
	c.compactRootOrderLocked()
}'''
assert s.count(x)==1
s=s.replace(x,x.replace('\n\tc.compactRootOrderLocked()',''))
i=s.index('func (c *repReadCache) evictLocked()')
j=s.index('\n// repCache returns',i)
part=s[i:j]
end=part.rfind("\n}")
assert end>0 and not part[end+2:].strip()
part=part[:end]+"\n\tif c.staleRootOrder >= 128 { c.compactRootOrderLocked() }"+part[end:]
b.write_text(s[:i]+part+s[j:])
