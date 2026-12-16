#!/usr/bin/env python3
from pathlib import Path
from sys import argv
a,b=map(Path,argv[1:])
s=a.read_text()
def one(x,y):
    global s
    assert s.count(x)==1,(x,s.count(x))
    s=s.replace(x,y)
when='''	defer func() {
		if d.offs == nil { // computed once, before the descriptor is shared
			d.offs = d.computeOffsets()
		}
	}()
'''
one(when,'')
x='''	if sum != d.Size {
		return fmt.Errorf("%w: refs sum to %d, size says %d", errRepDescriptor, sum, d.Size)
	}
	return nil
'''
one(x,x.replace('\treturn nil\n','''	if d.offs==nil {
		if len(d.Refs)>=32 && uint64(d.Size)<=uint64(^uint32(0)) {
			d.offs=d.packOffsets()
		} else {
			d.offs=d.computeOffsets()
		}
	}
	return nil
'''))
begin=s.index('// offsets returns the cumulative')
end=s.index('// repRoot is the optional',begin)
s=s[:begin]+'''// repDescOffsetView covers every cumulative endpoint without changing the
// authenticated ref array. Above 4 GiB it keeps full-width absolute offsets.
type repDescOffsetView struct {
	words []int64
	packed bool
}
func (v repDescOffsetView) at(i int) int64 {
	if !v.packed { return v.words[i] }
	return int64(uint32(uint64(v.words[i/2]) >> (uint(i&1)*32)))
}
func (d *repDesc) packOffsets() []int64 {
	words:=make([]int64,(len(d.Refs)+2)/2)
	var end int64
	for i,r:=range d.Refs {
		end+=int64(r.Len)
		j:=i+1
		if j&1!=0 {
			words[j/2]|=int64(uint64(end)<<32)
		}else{
			words[j/2]=end
		}
	}
	return words
}
// offsets supplies the dense or compact immutable roots. The fallback never
// mutates a shared descriptor.
func (d *repDesc) offsets() repDescOffsetView {
	if d.offs != nil {return repDescOffsetView{d.offs,len(d.offs)!=len(d.Refs)+1}}
	return repDescOffsetView{words:d.computeOffsets()}
}

'''+s[end:]
i=s.index('func (src *storeRepSource) ReadAt(')
j=s.index('\n}',i)+2
p=s[i:j]
for x,y in (('offs[k+1]','offs.at(k+1)'),('offs[k]','offs.at(k)'),('offs[i]','offs.at(i)')):
    assert x in p
    p=p.replace(x,y)
s=s[:i]+p+s[j:]
b.write_text(s)
