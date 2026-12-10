from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('type dwDcore_pageView struct')
b=s.index('// forward returns',a)
r=s[a:b]
o='''	order []int64
	cap   int'''
n='''	order []int64
    head int
    lastN int64
    last []byte
    mode int64
	cap   int'''
assert r.count(o)==1
r=r.replace(o,n,1)
o='''	return &dwDcore_pageView{r: r, size: size, psz: int64(psz), pages: map[int64][]byte{}, cap: cap}'''
n='''    v:=&dwDcore_pageView{r:r,size:size,psz:int64(psz),cap:cap,mode:ma1049Mode.Load()}
    if v.mode&2==0 {v.pages=map[int64][]byte{}}
    return v'''
assert r.count(o)==1
r=r.replace(o,n,1)
o='''	if p, ok := v.pages[n]; ok {
		return p
	}'''
n='''    if v.mode&4!=0 && v.last!=nil && v.lastN==n {return v.last}
	if p, ok := v.pages[n]; ok {
        if v.mode&4!=0 {v.lastN,v.last=n,p}
		return p
	}'''
assert r.count(o)==1
r=r.replace(o,n,1)
o='''	var p []byte
	if len(v.order) >= v.cap { // evict oldest, reuse its buffer
		old := v.order[0]
		v.order = v.order[1:]
		p = v.pages[old]
		delete(v.pages, old)
	} else {
		p = make([]byte, v.psz)
	}'''
n='''	var p []byte
    slot:=-1
	if len(v.order) >= v.cap { // evict oldest, reuse its buffer
        i:=0
        if v.mode&1!=0 {i=v.head;slot=i;v.head++;if v.head==v.cap{v.head=0}}
		old := v.order[i]
        if v.mode&1==0 {v.order = v.order[1:]}
        if v.mode&4!=0&&v.lastN==old {v.last=nil}
		p = v.pages[old]
		delete(v.pages, old)
	} else {
		p = make([]byte, v.psz)
	}'''
assert r.count(o)==1
r=r.replace(o,n,1)
o='''	v.pages[n] = p
	v.order = append(v.order, n)'''
n='''    if v.pages==nil {v.pages=make(map[int64][]byte)}
	v.pages[n] = p
    if slot>=0 {v.order[slot]=n} else {v.order=append(v.order,n)}
    if v.mode&4!=0 {v.lastN,v.last=n,p}'''
assert r.count(o)==1
r=r.replace(o,n,1)
(p/'src'/'zeros3.go').write_text(s[:a]+r+s[b:])
