from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func dwDcoreOpenWRecord(');b=s.index('// Frames returns',a)
r=s[a:b]
o='''	var tpos int64
	ppos := int64(len(dwDcore_wMagic))'''
n='''    mode:=ma1043Mode.Load()
    if mode&1!=0 && n>0 {
     // Every row contains two nonempty varints, the mode and 32 digest bytes.
     if n>uint64(len(c.b))/35 {return nil,dwDcoreErrWindowFormat}
     k:=int(n)
     rec.frames=make([]dwDcore_frameRec,0,k)
     both:=make([]int64,k*2)
     rec.tstart=both[:0:k]
     rec.pstart=both[k:k:k*2]
    }
	var tpos int64
	ppos := int64(len(dwDcore_wMagic))'''
assert r.count(o)==1
r=r.replace(o,n,1)
o='''		f.mode = mb[0]
		if tpos >'''
n='''		f.mode = mb[0]
        if mode&2!=0 {
         if i==0 {rec.ma1043Stride=f.tlen} else if f.tlen!=rec.ma1043Stride && (i+1<n || f.tlen>rec.ma1043Stride) {rec.ma1043Stride=0}
        }
		if tpos >'''
assert r.count(o)==1
s=s[:a]+r.replace(o,n,1)+s[b:]
f='cardinality comment unused'
o='''	maxWindow int64
	segmented bool // ZW2, ZW3'''
n='''	maxWindow int64
    ma1043Stride int64
	segmented bool // ZW2, ZW3'''
assert s.count(o)==1
s=s.replace(o,n,1)
o='''func (w *dwDcoreWRecord) frameAt(off int64) int {
	return sort.Search'''
n='''func (w *dwDcoreWRecord) frameAt(off int64) int {
    if w.ma1043Stride>0 {return int(off/w.ma1043Stride)}
	return sort.Search'''
assert s.count(o)==1
s=s.replace(o,n,1)
a=s.index('func dwDcore_writeTable(');b=s.index('\n}\n',a)+3
r=s[a:b]
o='''	var tbl []byte
	tbl = append(tbl, baseSHA[:]...)'''
n='''	var tbl []byte
    if ma1043Mode.Load()&4!=0 {
     length:=64+dwDcore_uvLen(uint64(bsize))+dwDcore_uvLen(uint64(tsize))+dwDcore_uvLen(uint64(len(recs)))
     for _,r:=range recs {length+=33+dwDcore_uvLen(uint64(r.tlen))+dwDcore_uvLen(uint64(r.plen))}
     tbl=make([]byte,0,length)
    }
	tbl = append(tbl, baseSHA[:]...)'''
assert r.count(o)==1
(p/'src'/'zeros3.go').write_text(s[:a]+r.replace(o,n,1)+s[b:])
