from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('type locRun struct {');b=s.index('// locRunWriter streams',a)
x=s[a:b]
k='tbl      []uint32 // tbl[b+1] is the end of bucket b'
assert x.count(k)==1
x=x.replace(k,k+'\n\tbucketBase []uint32\n\tbucketByte []uint8',1)
k='int64(len(r.tbl))*4 + int64(len(r.packs))*200'
assert x.count(k)==1
x=x.replace(k,'int64(len(r.tbl)+len(r.bucketBase))*4 + int64(len(r.bucketByte)) + int64(len(r.packs))*200',1)
s=s[:a]+x+s[b:]
a=s.index('func openLocRun(');b=s.index('// spanN is span',a)
x=s[a:b];k='\tr.mapRows()'
assert x.count(k)==1
x=x.replace(k,'\tif ma2879Compact.Load()&&r.count>=65536 {r.ma2879CompactBuckets()}\n'+k,1)
struct='''var ma2879Compact atomic.Bool

func (r *locRun) ma2879CompactBuckets(){
	for i,v:=range r.tbl{
		if v-r.tbl[i&^31]>255{return}
	}
	base:=make([]uint32,(len(r.tbl)+31)/32)
	offset:=make([]uint8,len(r.tbl))
	for i:=range base{base[i]=r.tbl[i*32]}
	for i,v:=range r.tbl{offset[i]=uint8(v-base[i>>5])}
	r.bucketBase,r.bucketByte=base,offset
	r.tbl=nil
}

func (r *locRun) ma2879Bounds(b uint32)(uint32,uint32){
	if r.bucketByte==nil{return r.tbl[b],r.tbl[b+1]}
	return r.bucketBase[b>>5]+uint32(r.bucketByte[b]),
		r.bucketBase[(b+1)>>5]+uint32(r.bucketByte[b+1])
}

'''
s=s[:a]+struct+x+s[b:]
a=s.index('func (r *locRun) spanN(');b=s.index('\n}',s.index('func (r *locRun) checkRow(',a))+2
x=s[a:b]
for old,new in [
 ('lo[k], hi[k], fps[k] = r.tbl[b], r.tbl[b+1], fp','lo[k], hi[k] = r.ma2879Bounds(b)\n\t\tfps[k] = fp'),
 ('return r.spanIn(r.tbl[b], r.tbl[b+1], fp)','lo,hi:=r.ma2879Bounds(b)\n\treturn r.spanIn(lo,hi,fp)'),
 ('if i >= uint32(r.count) || r.fps[i] != fp || i < r.tbl[b] || i >= r.tbl[b+1] {','lo,hi:=r.ma2879Bounds(b)\n\tif i >= uint32(r.count) || r.fps[i] != fp || i < lo || i >= hi {')
]:
 assert x.count(old)==1,old
 x=x.replace(old,new,1)
Path(sys.argv[2]).write_text(s[:a]+x+s[b:])
