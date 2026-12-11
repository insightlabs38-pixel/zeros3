from pathlib import Path
p=Path(__file__).resolve().parent/'src'/'zeros3.go'
s=p.read_text()
a=s.index('func (r *remoteStore) fill(')
b=s.index('// readAt reads p',a)
f=s[a:b]
x='''	if name != "" {
		// Pages the disk cache holds intact'''
y='''	if name != "" && ma1581Batch && len(owned)>=4 {
		owned=r.ma1581Local(name,size,pages,owned,first)
	} else if name != "" {
		// Pages the disk cache holds intact'''
assert f.count(x)==1
f=f.replace(x,y)
t='''
var ma1581Batch bool
const ma1581Max=8
var ma1581Tmp=sync.Pool{New: func()any{
	b:=make([]byte,ma1581Max*(remotePageBytes+8))
	return &b
}}
func (r *remoteStore) ma1581Local(name string, size int64, pages []*remotePage, owned []int64, first int64) []int64 {
	c:=r.disk
	f,fh:=c.file(name,false)
	if f==nil {
		c.stats.DiskMisses.Add(int64(len(owned)))
		return owned
	}
	scratch:=ma1581Tmp.Get().(*[]byte)
	defer ma1581Tmp.Put(scratch)
	keep:=owned[:0]
	slot:=c.slot()
	for lo:=0;lo<len(owned);{
		hi:=lo+1
		for hi<len(owned)&&hi-lo<ma1581Max&&owned[hi]==owned[hi-1]+1{hi++}
		offset:=owned[lo]
		nLast:=min(remotePageBytes,size-owned[hi-1]*remotePageBytes)
		buf:=(*scratch)[:int64(hi-lo-1)*slot+nLast+8]
		nRead,_:=fh.ReadAt(buf,offset*slot)
		var ready [ma1581Max]*remotePage
		count:=0
		for i,idx:=range owned[lo:hi]{
			at:=int64(i)*slot
			n:=min(remotePageBytes,size-idx*remotePageBytes)
			if at+n+8>int64(nRead)||string(buf[at+n:at+n+4])!=remoteDiskMagic {
				c.stats.DiskMisses.Add(1)
				keep=append(keep,idx)
				continue
			}
			d:=buf[at:at+n]
			if binary.LittleEndian.Uint32(buf[at+n+4:at+n+8])!=remoteDiskCRC(idx,d){
				c.stats.DiskCorrupt.Add(1)
				c.drop(name,idx)
				keep=append(keep,idx)
				continue
			}
			p:=pages[idx-first]
			p.data=slices.Clone(d)
			ready[count]=p
			count++
		}
		if count!=0 {
			c.stats.DiskHits.Add(int64(count))
			r.settle(ready[:count],nil)
		}
		lo=hi
	}
	return keep
}

'''
p.write_text(s[:a]+f+t+s[b:])
