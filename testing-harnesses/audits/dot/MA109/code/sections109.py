from pathlib import Path
import sys
src,dst=sys.argv[1:];s=Path(src).read_text()
n='var ma109ValueRead bool'
assert s.count(n)==1;s=s.replace(n,n+'\nvar ma109Opaque bool')
a=s.index('func (k *repDXwalker) dataItems2(');z=s.index('\n// Port source',a)
f=s[a:z]
begin='\n\t\t\tfor j := uint32(0); j < n && c.err == nil; j++ {'
end='\n\t\tcase repDXTypeAnnoDir:'
x=f.index(begin);y=f.index(end,x)
f=f[:x]+'''
			if ma109Opaque && c.err==nil && (!slots || !k.o.Offsets) {
				c.p+=int64(n)*4
			}else{'''+f[x:y]+'''
			}'''+f[y:]
begin='\n\t\t\tfor j := uint64(0); j < tot && c.err == nil; j++ {'
x=f.index(begin);y=f.index('\n\t\t}\n\t\tif c.err',x)
f=f[:x]+'''
			if ma109Opaque && c.err==nil && !slots {
				c.p+=int64(tot)*8
			}else{'''+f[x:y]+'''
			}'''+f[y:]
Path(dst).write_text(s[:a]+f+s[z:])
