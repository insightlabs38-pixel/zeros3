#!/usr/bin/env python3
import sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
insert=Path(sys.argv[2]).read_text().split('package main\n',1)[1]
spot=s.index('\n// ---- range encoder', s.index('func lzrcDecode('))
old='''wp := dict.wins.Get().(*[]byte)
		w := (*wp)[:len(dict.data)+len(dst)]
		m := *dict.model
		err := lzrcDecode(w, len(dict.data), p, &m)
		if err == nil {
			copy(dst, w[len(dict.data):])
		}
		dict.wins.Put(wp)'''
assert s.count(old)==1
s=s[:spot]+'\n'+insert+s[spot:]
s=s.replace(old,'''m := *dict.model
		err := lzrcVirtual158(dst,dict.data,p,&m)''')
sys.stdout.write(s)
