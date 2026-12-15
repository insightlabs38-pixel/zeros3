from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
lo=s.index('func (b *remoteBody) readIndex(')
hi=s.index('// spanReadable',lo)
p=s[lo:hi]
x='''		if i := slices.Index(c.order, k); i >= 0 {
			c.order = append(slices.Delete(c.order, i, i+1), k)
		}'''
assert p.count(x)==1
p=p.replace(x,'''		if len(c.order) == 0 || c.order[len(c.order)-1] != k {
			if i := slices.Index(c.order, k); i >= 0 {
				c.order = append(slices.Delete(c.order, i, i+1), k)
			}
		}''')
b.write_text(s[:lo]+p+s[hi:])
