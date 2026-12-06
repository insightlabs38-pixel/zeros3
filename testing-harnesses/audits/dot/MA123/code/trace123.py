from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('type packWindows struct {');b=s.index('// readAt reads n bytes at off',a)
g=s[a:b]
needle='k, err := f.ReadAt(buf, start)'
assert g.count(needle)==1
g=g.replace(needle,'''if ma123BeforeRead != nil {ma123BeforeRead(path,start,end)}
	'''+needle)
k='if wait != nil {\n\t\t<-wait.done'
if k in g:g=g.replace(k,'''if wait != nil {
		if ma123Wait != nil {ma123Wait(path,off,need)}
		<-wait.done''')
Path(sys.argv[2]).write_text(s[:a]+g+s[b:])
