from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('type repZSmatchModel struct {')
j=s.index('func repZSlce(',i)
p=s[i:j]
x='''	head   []uint32 // hash -> position+1 (frame-relative, wraps at 2^32)'''
assert p.count(x)==1
p=p.replace(x,x+'''
	sparse []uint64 // key=hash+1 in upper half, original position+1 in lower half
	sparseBits uint''')
x='''	return &repZSmatchModel{window: window, hbits: hb, head: make([]uint32, 1<<hb), prev: make([]uint32, size), mask: size - 1, lo: math.MaxInt64}'''
assert p.count(x)==1
p=p.replace(x,'''	m:=&repZSmatchModel{window:window,hbits:hb,prev:make([]uint32,size),mask:size-1,lo:math.MaxInt64}
	if ma3678SparseHead && span>0 && span <= window/32 && window >= 1<<20 {
		bits:=uint(5)
		for int64(1)<<bits<2*span {bits++}
		m.sparseBits=bits
		m.sparse=make([]uint64,1<<bits)
		ma3678Routed.Add(1)
	} else {
		m.head=make([]uint32,1<<hb)
	}
	return m''')
x='''	m.prev[uint32(m.ins)&m.mask] = m.head[h]
		m.head[h] = uint32(m.ins) + 1'''
assert p.count(x)==1
p=p.replace(x,'''	if m.sparse!=nil{
			m.prev[uint32(m.ins)&m.mask]=m.ma3678Put(h,uint32(m.ins)+1)
		}else{
			m.prev[uint32(m.ins)&m.mask]=m.head[h]
			m.head[h]=uint32(m.ins)+1
		}''')
x='''	p := m.head[m.hash(cur)]'''
assert p.count(x)==1
p=p.replace(x,'''	h:=m.hash(cur)
	var p uint32
	if m.sparse!=nil{p=m.ma3678Get(h)}else{p=m.head[h]}''')
helper='''var ma3678SparseHead bool
var ma3678Routed,ma3678Promoted atomic.Int64

func(m *repZSmatchModel)ma3678Slot(h uint32) uint32{
	return h*2654435761>>(32-m.sparseBits)
}
func(m *repZSmatchModel)ma3678Put(h,value uint32)uint32{
	slot:=m.ma3678Slot(h)
	mask:=uint32(len(m.sparse)-1)
	for k:=0;k<min(32,len(m.sparse));k++{
		e:=m.sparse[slot]
		key:=uint32(e>>32)
		if key==0||key==h+1{
			m.sparse[slot]=uint64(h+1)<<32|uint64(value)
			return uint32(e)
		}
		slot=(slot+1)&mask
	}
	// Unexpected wider coverage shouldn't change the hash semantics.
	ma3678Promoted.Add(1)
	m.head=make([]uint32,1<<m.hbits)
	for _,e:=range m.sparse{if e!=0{m.head[uint32(e>>32)-1]=uint32(e)}}
	m.sparse=nil
	old:=m.head[h];m.head[h]=value
	return old
}
func(m *repZSmatchModel)ma3678Get(h uint32)uint32{
	slot:=m.ma3678Slot(h)
	mask:=uint32(len(m.sparse)-1)
	for k:=0;k<min(32,len(m.sparse));k++{
		e:=m.sparse[slot]; key:=uint32(e>>32)
		if key==h+1{return uint32(e)}
		if key==0{return 0}
		slot=(slot+1)&mask
	}
	return 0
}
'''
b.write_text(s[:i]+helper+p+s[j:])
