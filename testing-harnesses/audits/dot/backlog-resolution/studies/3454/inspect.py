import pathlib,sys,json,hashlib,struct,collections
# Reuse the independent raw core reader and its original source manifest.
path=pathlib.Path(__file__).resolve().parent.parent/'3450/inspect.py'
exec(compile(path.read_text().split('out=[]\nfor m in manifest')[0],str(path),'exec'))
class Split(EROFS):
 def __init__(self,p,tar):
  self.f=p.open('rb');self.size=p.stat().st_size;self.external=tar.open('rb');self.external_size=tar.stat().st_size
  b=self.rd(1024,128);assert u32(b,0)==0xe0f5e1e2;self.bl=1<<b[12];self.meta=u32(b,40)*self.bl;self.xbase=u32(b,44)*self.bl;self.root=u16(b,14);self.compat=u32(b,8);self.incompat=u32(b,80);self.epoch=u64(b,24);self.nsec=u32(b,32);self.ino_count=u64(b,16)
  assert self.incompat==8 and u16(b,86)==1 and self.bl==512 and self.compat&1==0
  slot=self.rd(128*u16(b,88),128);self.blocks=u32(slot,64);self.unified=u32(slot,68);assert self.blocks*self.bl==self.external_size and self.unified*self.bl==self.size;self.index_entries=0;self.external_bytes=0
 def data(self,n):
  if n['layout']!=4:return super().data(n)
  sz,u,tail=n['size'],n['u'],n['tail'];chunk=self.bl<<(u&31);assert u&32 and u&~63==0;tail=(tail+7)&~7;out=bytearray()
  for at in range(0,sz,chunk):
   row=self.rd(tail+8*(at//chunk),8);dev=u16(row,2);block=u32(row,4);z=min(chunk,sz-at);self.index_entries+=1
   if block==0xffffffff:out.extend(bytes(z));continue
   if dev==0 and self.unified<=block<self.unified+self.blocks:dev=1;block-=self.unified
   if dev==0:out.extend(self.rd(block*self.bl,z))
   else:
    assert dev==1 and block*self.bl<=self.external_size-z;self.external.seek(block*self.bl);b=self.external.read(z);assert len(b)==z;out.extend(b);self.external_bytes+=z
  return bytes(out)
# The separate tar omitted binary-valued user.unique; other real text xattrs
# were retained in PAX, and the independent raw reader must establish them.
for r in expected.values():
 if 'xattrs' in r:r['xattrs'].pop('user.unique',None)
p=root/'split3453/index-1.img';tar=root/'split3453/source.tar';x=Split(p,tar);q=x.report();q.update(index_entries=x.index_entries,external_bytes=x.external_bytes,device_blocks=x.blocks,unified_start=x.unified,index_sha=sha(p.read_bytes()),tar_sha=sha(tar.read_bytes()));print(json.dumps(q,indent=2,ensure_ascii=False))
