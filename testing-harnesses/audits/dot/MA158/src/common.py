#!/usr/bin/env python3
import sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
virtual=Path(sys.argv[2]).read_text().split("package main\n",1)[1]
help=virtual[:virtual.index('func lzrcVirtual158(')]
dec=virtual[virtual.index('func lzrcVirtual158('):]
i=s.index("func lzrcDecode(")
j=s.index("\n// ---- range encoder",i)
dec=dec.replace('func lzrcVirtual158(dst, dictionary, src []byte, m *lzrcModel) error {\n\tstart := len(dictionary)',
'''func lzrcDecodeView158(dst, dictionary []byte, start int, src []byte, m *lzrcModel) error {
	offset := len(dictionary)''')
dec=dec.replace('start+len(dst)','offset+len(dst)').replace('start + len(dst)','offset + len(dst)').replace('pos-start','pos-offset').replace('pos - start','pos - offset')
assert 'pos, end := start, offset' in dec
wr='''func lzrcDecode(win []byte,start int,src []byte,m *lzrcModel) error {
	return lzrcDecodeView158(win,nil,start,src,m)
}
'''
s=s[:i]+wr+help+dec+s[j:]
old='''wp := dict.wins.Get().(*[]byte)
		w := (*wp)[:len(dict.data)+len(dst)]
		m := *dict.model
		err := lzrcDecode(w, len(dict.data), p, &m)
		if err == nil {
			copy(dst, w[len(dict.data):])
		}
		dict.wins.Put(wp)'''
assert s.count(old)==1
s=s.replace(old,'''m := *dict.model
		err := lzrcDecodeView158(dst,dict.data,len(dict.data),p,&m)''')
sys.stdout.write(s)
