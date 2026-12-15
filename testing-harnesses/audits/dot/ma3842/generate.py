from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
lo=s.index('func concatRangeSupported(');hi=s.index('func concatReadRange(',lo)
p=s[lo:hi]
x='''	for i := range rep.Members {
		m := &rep.Members[i]'''
assert p.count(x)==1
p=p.replace(x,'''	for i := range rep.Members {
		if ma3842Short && pos >= end {
			break
		}
		m := &rep.Members[i]''')
b.write_text(s[:lo]+p+s[hi:])
