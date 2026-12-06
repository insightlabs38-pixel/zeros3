#!/usr/bin/env python3
import sys
from pathlib import Path
base=Path(sys.argv[1]).read_text()
v=Path(sys.argv[2]).read_text().split("package main\n",1)[1]
control=sys.argv[3]
name=sys.argv[4]
if control!='none':
 f=Path(control).read_text()
 begin=f.index('func '+name+'(')
 end=f.find('\nfunc ',begin+1)
 # The fast-arm generator shares named immutable-history helpers from
 # the virtual predecessor; preserve those exact definitions.
 v=v[:v.index('func lzrcVirtual158(')]+f[begin:end if end>=0 else len(f)]
a=base.index('\n// ---- range encoder',base.index('func lzrcDecode('))
old='''wp := dict.wins.Get().(*[]byte)
		w := (*wp)[:len(dict.data)+len(dst)]
		m := *dict.model
		err := lzrcDecode(w, len(dict.data), p, &m)
		if err == nil {
			copy(dst, w[len(dict.data):])
		}
		dict.wins.Put(wp)'''
assert base.count(old)==1
s=base[:a]+'\n'+v+base[a:]
s=s.replace(old,'m := *dict.model\n\t\terr := '+name+'(dst,dict.data,p,&m)')
sys.stdout.write(s)
