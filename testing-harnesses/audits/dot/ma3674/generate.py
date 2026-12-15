from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func (m *repZSmatchModel) advance(')
j=s.index('func repZSlce(',i)
p=s[i:j]
x='''	for ; m.ins < limit; m.ins++ {'''
assert p.count(x)==1
p=p.replace(x,'''	if ma3674Mode&2!=0 {
		if m.ins<limit {
			buf:=v.buf[m.ins-v.base:limit-v.base+3]
			at:=uint32(m.ins)
			for k:=0;k+3<len(buf);k++ {
				h:=(binary.LittleEndian.Uint32(buf[k:])*2654435761)>>(32-m.hbits)
				m.prev[at&m.mask]=m.head[h]
				m.head[h]=at+1
				at++
			}
			m.ins=limit
		}
		return
	}
	for ; m.ins < limit; m.ins++ {''')
x='''		if repZSlce(v.buf[src-v.base:], cur) >= repZSminMatch && fn(src) {'''
assert p.count(x)==1
p=p.replace(x,'''		if ma3674Mode&1!=0 {
			if binary.LittleEndian.Uint32(v.buf[src-v.base:])==binary.LittleEndian.Uint32(cur)&&fn(src){return}
		} else if repZSlce(v.buf[src-v.base:],cur)>=repZSminMatch&&fn(src){return}
		if false {''')
p=p.replace('''		if false {
			return
		}
''','')
b.write_text(s[:i]+'var ma3674Mode int\n\n'+p+s[j:])
