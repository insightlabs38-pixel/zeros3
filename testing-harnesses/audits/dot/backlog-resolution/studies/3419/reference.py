import sys,pathlib,json,hashlib,struct
root=pathlib.Path(__file__).resolve().parent.parent
s=(root/'3404/reference.py').read_text().split('results=[]')[0]
# Load exact base reference with documented inline features enabled; no
# other semantics are changed.
inner=(root/'3386/inspect.py').read_text().split('base=pathlib.Path(sys.argv[1]);')[0].replace('self.inc&~0x22c2','self.inc&~0xa2c2').replace('flags&~0x80000==0','flags&~0x10080000==0 and not flags&0x10000000 and flags&0x80000 or flags&~0x10080000==0 and not flags&0x80000 and flags&0x10000000 or flags&~0x80000==0')
# Simplify flag predicate explicitly: inline and extent are exclusive.
inner=inner.replace('assert flags&~0x10080000==0 and not flags&0x10000000 and flags&0x80000 or flags&~0x10080000==0 and not flags&0x80000 and flags&0x10000000 or flags&~0x80000==0','assert flags&~0x10080000==0 and flags&0x10080000!=0x10080000')
exec(compile(inner,'base_inline_reference','exec'))
# Reuse the independently verified attribute parser, not the base execution.
exec(compile(s[s.index('prefix={'):],'xattr_helper','exec'))
orig_chunks=Image.chunks;orig_directory=Image.directory
def inline(x,r):
 attrs,loc=attributes(x,r);assert 'system.data' in attrs and loc['system.data']=='inode'
 return r['raw'][40:100],attrs['system.data']
def chunks(self,r):
 if r['flags']&0x10000000:
  a,b=inline(self,r);assert r['size']<=len(a)+len(b)
  yield (a+b)[:r['size']],False
 else:yield from orig_chunks(self,r)
def directory(self,r):
 if not r['flags']&0x10000000:return orig_directory(self,r)
 a,b=inline(self,r);assert r['size']<=len(a)+len(b)
 parent=U32(a,0);out=[('.',r['n'],2),('..',parent,2)]
 # The two regions are distinct dirent blocks. No directory checksum tail
 # lives in either; the previously verified inode checksum covers both.
 for region in (a[4:],b):
  at=0
  while at<len(region):
   assert len(region)-at>=8;n,rec,l,k=U32(region,at),U16(region,at+4),region[at+6],region[at+7]
   assert rec>=8 and rec%4==0 and at+rec<=len(region) and l<=rec-8
   if n:
    name=region[at+8:at+8+l].decode();assert name not in ('.','..');out.append((name,n,k))
   at+=rec
 return out
Image.chunks=chunks;Image.directory=directory
base=pathlib.Path(sys.argv[1]);results=[]
for n in (3416,3417):
 p=base/f'zs-ext-inline{n}/inline.img';m=json.load(open(root/f'{n}/out/result.json'));x=Image(p);r=x.report()
 for want in m['rows']:
  got=next(z for z in r['records'] if z['path']==want['path']);assert got['sha']==want['sha'] and got['size']==want['size'] and got['inode']==want['inode']
 details=[]
 for z in r['records']:
  inode=x.inode(z['inode'])
  if inode['flags']&0x10000000:
   a,b=inline(x,inode);details.append(dict(path=z['path'],size=z['size'],kind=z['kind'],primary=len(a),secondary=len(b)))
 results.append(dict(source=n,wire_sha=m['wire_sha'],records=len(r['records']),inline=details))
print(json.dumps(dict(receipts=results),indent=2))
