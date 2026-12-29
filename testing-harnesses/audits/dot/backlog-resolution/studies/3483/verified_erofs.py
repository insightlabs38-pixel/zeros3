import pathlib,sys,json,hashlib,struct,collections
rootpath=pathlib.Path(__file__).resolve().parent.parent;base=pathlib.Path(sys.argv[1]);ref=json.load(open(rootpath/'3476/out/result.json'))['rows'];oracle=json.load(open(rootpath/'3477/out/result.json'))['rows']
class Verified:
 def __init__(self,m,flip=None):
  self.m=m;self.raw=(base/m['data']).open('rb');self.hash=(base/'zs-verity3476'/m['hash_file']).open('rb');self.salt=b''if m['salt']=='-'else bytes.fromhex(m['salt']);self.db=m['data_block'];self.hb=m['hash_block'];self.fan=self.hb//32;self.size=m['data_size'];self.root=bytes.fromhex(m['root_hash']);self.pos=0;self.flip=flip;self.data_reads=0;self.hash_reads=0;self.unique_hash=set();self.unique_data=set();self.logical_bytes=0
  spec=next(x for x in oracle if x['name']==m['name']and x['salt']==m['salt']);self.offsets=spec['level_offsets'];self.counts=spec['level_counts']
 def dig(self,b):return hashlib.sha256(self.salt+b).digest()
 def block(self,index):
  self.raw.seek(index*self.db);b=self.raw.read(self.db);assert len(b)==self.db;self.data_reads+=1;self.unique_data.add(index)
  if self.flip is not None and index*self.db<=self.flip<(index+1)*self.db:
   a=bytearray(b);a[self.flip%self.db]^=1;b=bytes(a)
  proof=self.dig(b);j=index
  for offset,count in zip(self.offsets,self.counts):
   block,slot=divmod(j,self.fan);assert block<count;pos=offset+block*self.hb;self.hash.seek(pos);q=self.hash.read(self.hb);self.hash_reads+=1;self.unique_hash.add(pos);assert len(q)==self.hb and q[slot*32:(slot+1)*32]==proof;proof=self.dig(q);j=block
  assert proof==self.root;return b
 def seek(self,n):assert 0<=n<=self.size;self.pos=n;return n
 def read(self,n):
  assert 0<=n<=self.size-self.pos;out=bytearray();at=self.pos
  while len(out)<n:
   j,o=divmod(at,self.db);b=self.block(j);k=min(n-len(out),self.db-o);out.extend(b[o:o+k]);at+=k
  self.pos=at;self.logical_bytes+=n;return bytes(out)
 def receipt(self):return dict(logical_bytes=self.logical_bytes,data_blocks=self.data_reads,unique_data_blocks=len(self.unique_data),hash_blocks=self.hash_reads,unique_hash_blocks=len(self.unique_hash),data_read_bytes=self.data_reads*self.db,hash_read_bytes=self.hash_reads*self.hb)
# Reuse independently authored EROFS source reader, substituting only
# the actual authenticated block source.
source=(rootpath/'3450/inspect.py').read_text().split('out=[]\nfor m in manifest')[0]
sys.argv=[sys.argv[0],str(base/'zs-erofs3448'),str(rootpath/'3448/out/result.json')];exec(compile(source,'core-reader','exec'))
class CoreVerified(EROFS):
 def __init__(self,m):
  self.f=Verified(m);self.size=m['data_size'];b=self.rd(1024,128);assert u32(b,0)==0xe0f5e1e2
  self.bl=1<<b[12];self.meta=u32(b,40)*self.bl;self.xbase=u32(b,44)*self.bl;self.root=u16(b,14);self.compat=u32(b,8);self.incompat=u32(b,80);self.epoch=u64(b,24);self.nsec=u32(b,32);self.ino_count=u64(b,16)
  chk=bytearray(self.rd(1024,self.bl-1024));chk[4:8]=bytes(4);assert crc(chk)==u32(b,4)
def get(name,salt):return next(x for x in ref if x['name']==name and x['salt']==salt)
salt='-';core=CoreVerified(get('compact',salt));a=core.report();a=dict(paths=a['records'],source=core.f.receipt())
# Split-device raw semantic reader, authenticated independently on both
# primary metadata and extra data devices.
split_src=(rootpath/'3454/inspect.py').read_text();part=split_src[split_src.index('class Split(EROFS):'):split_src.index('# The separate tar')];exec(compile(part,'split-reader','exec'))
class VerifiedSplit(Split):
 def __init__(self,p,t):
  self.f=Verified(p);self.size=p['data_size'];self.external=Verified(t);self.external_size=t['data_size'];b=self.rd(1024,128);self.bl=1<<b[12];self.meta=u32(b,40)*self.bl;self.xbase=u32(b,44)*self.bl;self.root=u16(b,14);self.compat=u32(b,8);self.incompat=u32(b,80);self.epoch=u64(b,24);self.nsec=u32(b,32);self.ino_count=u64(b,16)
  slot=self.rd(128*u16(b,88),128);self.blocks=u32(slot,64);self.unified=u32(slot,68);self.index_entries=0;self.external_bytes=0
for r in expected.values():
 if 'xattrs'in r:r['xattrs'].pop('user.unique',None)
sp=VerifiedSplit(get('split',salt),get('source',salt));b=sp.report();b=dict(paths=b['records'],primary=sp.f.receipt(),extra=sp.external.receipt())
bad=Verified(get('source',salt),flip=1024);bad.seek(1024)
try:bad.read(16);raise RuntimeError('owned changed source not refused')
except AssertionError:pass
print(json.dumps(dict(core=a,split=b,controlled_wrong_payload_refused=True),indent=2))
