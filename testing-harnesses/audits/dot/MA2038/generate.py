from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def replace(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b,1)
def region(a,b,x,y):
 global s
 i=s.index(a);j=s.index(b,i)
 assert s[i:j].count(x)==1,(x,s[i:j].count(x))
 s=s[:i]+s[i:j].replace(x,y,1)+s[j:]
replace('type remoteDiskCache struct {','var ma2038Aligned atomic.Bool\n\ntype remoteDiskCache struct {\n aligned bool')
replace('c := &remoteDiskCache{dir: dir, limit: limit, stats: stats, files: map[string]*remoteDiskFile{}}','c := &remoteDiskCache{dir:dir,limit:limit,stats:stats,files:map[string]*remoteDiskFile{}, aligned:ma2038Aligned.Load()}')
a='r.names.Store(side.Key, remoteDiskName(r.cfg.Endpoint+"/"+r.cfg.Bucket+"/"+r.keyRoot(), side.Key, side.ObjectSHA256))'
b='''ns:=r.cfg.Endpoint+"/"+r.cfg.Bucket+"/"+r.keyRoot()
 if r.disk.aligned{ns+="/aligned-test-v2"}
 r.names.Store(side.Key,remoteDiskName(ns,side.Key,side.ObjectSHA256))'''
replace(a,b)
a='func (c *remoteDiskCache) slot() int64 { return remotePageBytes + 8 }'
replace(a,a+'''
func(c *remoteDiskCache) alignedOffsets(idx int64)(int64,int64){
 const pages=512
 span:=pages*remotePageBytes+4096
 slab,u:=idx/pages,idx%pages
 return slab*span+u*remotePageBytes,slab*span+pages*remotePageBytes+8*u
}
''')
a='''if _, err := fh.ReadAt(buf, idx*c.slot()); err != nil {'''
b='''var loadErr error
 if c.aligned{
  at,tag:=c.alignedOffsets(idx)
  _,loadErr=fh.ReadAt(buf[:n],at)
  if loadErr==nil{_,loadErr=fh.ReadAt(buf[n:],tag)}
 }else{_,loadErr=fh.ReadAt(buf,idx*c.slot())}
 if loadErr!=nil{'''
region('func (c *remoteDiskCache) get(', 'func (c *remoteDiskCache) put(',a,b)
a='''buf := make([]byte, len(data)+8)
	copy(buf, data)
	copy(buf[len(data):], remoteDiskMagic)
	binary.LittleEndian.PutUint32(buf[len(data)+4:], remoteDiskCRC(idx, data))
	if _, err := fh.WriteAt(buf, idx*c.slot()); err != nil {
		return
	}'''
b='''if c.aligned{
   at,tag:=c.alignedOffsets(idx)
   var checked [8]byte
   copy(checked[:],remoteDiskMagic)
   binary.LittleEndian.PutUint32(checked[4:],remoteDiskCRC(idx,data))
   if _,e:=fh.WriteAt(data,at);e!=nil{return}
   if _,e:=fh.WriteAt(checked[:],tag);e!=nil{return}
 }else{
   '''+a+'''
 }'''
region('func (c *remoteDiskCache) put(', '// drop clears page',a,b)
region('func (c *remoteDiskCache) drop(', '// evictTo removes','fh.WriteAt(make([]byte, 8), idx*c.slot()+remotePageBytes)','at:=idx*c.slot()+remotePageBytes\n if c.aligned{_,at=c.alignedOffsets(idx)}\n fh.WriteAt(make([]byte,8),at)')
p.write_text(s)
