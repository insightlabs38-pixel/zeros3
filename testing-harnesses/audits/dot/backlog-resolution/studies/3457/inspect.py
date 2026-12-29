import pathlib,sys,ctypes,subprocess,re
path=pathlib.Path(__file__).resolve().parent.parent/'3450/inspect.py'
source=path.read_text().split('out=[]\nfor m in manifest')[0]
# This is our own reference parser; adjust only feature admission and inode layout for legacy.
source=source.replace('self.incompat in (0,4) and u16(b,84)==0','self.incompat==0 and u16(b,84)==65535').replace('layout in (0,2,4)','layout in (0,1,2,4)')
exec(compile(source,str(path),'exec'))
lz4=ctypes.CDLL('liblz4.so.1');dec=lz4.LZ4_decompress_safe_partial;dec.argtypes=[ctypes.c_void_p,ctypes.c_void_p,ctypes.c_int,ctypes.c_int,ctypes.c_int];dec.restype=ctypes.c_int
class Legacy(EROFS):
 def __init__(self,p):super().__init__(p);self.clusters={};self.path=p
 def data(self,n):
  if n['layout']!=1:return super().data(n)
  if n['size']==0:return b''
  start=(n['tail']+7)&~7;assert self.rd(start,16)==bytes(16)
  count=(n['size']+self.bl-1)//self.bl;rows=[struct.unpack('<HHHH',self.rd(start+16+i*8,8))for i in range(count)]
  heads=[];last=-1
  for i,(typ,clusterofs,a,b)in enumerate(rows):
   assert typ in (0,1,2) and clusterofs<self.bl
   if typ==2:
    assert last>=0 and a==i-last and rows[last][1]==clusterofs and b>0 and i+b<=count
   else:
    logical=i*self.bl+clusterofs;assert logical<=n['size'] and (not heads or logical>heads[-1][0]);heads.append((logical,(b<<16)|a,typ,i));last=i
  assert heads[0][0]==0
  out=bytearray();spans=[]
  for j,(logical,block,t,i)in enumerate(heads):
   end=heads[j+1][0]if j+1<len(heads)else n['size'];length=end-logical
   if not length:assert end==n['size'];continue
   raw=self.rd(block*self.bl,self.bl)
   if t==0:
    assert length<=self.bl;data=raw[:length]
   else:
    buf=ctypes.create_string_buffer(length);got=dec(raw,buf,len(raw),length,length);assert got==length,(n['nid'],j,got,length);data=buf.raw
   assert len(data)==length;out.extend(data);spans.append(dict(logical=logical,length=length,physical=block*self.bl,encoded=self.bl,kind=t))
  assert len(out)==n['size'];self.clusters[n['nid']]=spans;return bytes(out)
p=root/'legacy-1.img';x=Legacy(p);q=x.report();q['compressed_files']=len(x.clusters);q['pclusters']=sum(len(v)for v in x.clusters.values());q['max_decoded']=max(a['length']for v in x.clusters.values()for a in v);q['wire_sha']=sha(p.read_bytes());q['selected_pclusters']={}
for r in q['selected']:
 if r['nid'] in x.clusters:
  spans=x.clusters[r['nid']];q['selected_pclusters'][r['path']]=dict(count=len(spans),first=spans[:3],last=spans[-2:])
print(json.dumps(q,indent=2,ensure_ascii=False))
