import pathlib,sys,ctypes,struct,hashlib
rootcode=pathlib.Path(__file__).resolve().parent.parent/'3450/inspect.py'
src=rootcode.read_text().split('out=[]\nfor m in manifest')[0].replace('self.incompat in (0,4) and u16(b,84)==0','self.incompat==1 and u16(b,84)==65535').replace('layout in (0,2,4)','layout in (0,2,3,4)')
exec(compile(src,str(rootcode),'exec'))
lib=ctypes.CDLL('liblz4.so.1');decode=lib.LZ4_decompress_safe;decode.argtypes=[ctypes.c_void_p,ctypes.c_void_p,ctypes.c_int,ctypes.c_int];decode.restype=ctypes.c_int
class Compact(EROFS):
 def __init__(self,p):super().__init__(p);self.encoded={};self.packs=collections.Counter()
 def data(self,n):
  if n['layout']!=3:return super().data(n)
  off=(n['tail']+7)&~7;hdr=self.rd(off,8);assert hdr[:4]==bytes(4) and u16(hdr,4) in (0,1) and hdr[6:]==bytes(2);adv=u16(hdr,4);base=off+8;count=(n['size']+self.bl-1)//self.bl
  initial=min(count,((32-base%32)%32)//4);middle=(count-initial)//16*16 if adv&1 else 0
  rows=[]
  for index in range(count):
   if index<initial:pos=base+4*index;width,vcnt=4,2
   elif index<initial+middle:pos=base+4*initial+2*(index-initial);width,vcnt=2,16
   else:pos=base+4*initial+2*middle+4*(index-initial-middle);width,vcnt=4,2
   packlen=width*vcnt;packoff=pos//packlen*packlen;slot=(pos-packoff)//width;pack=self.rd(packoff,packlen);packed=int.from_bytes(pack[:-4],'little');bits=(packlen-4)*8//vcnt;values=[(packed>>(i*bits))&((1<<bits)-1)for i in range(vcnt)];v=values[slot];kind=(v>>12)&3;lo=v&4095;assert v>>14==0 and kind in (0,1,2)
   block=None if kind==2 else u32(pack,packlen-4)+sum(((q>>12)&3)!=2 for q in values[:slot+1])
   rows.append(dict(kind=kind,lo=lo,slot=slot,vcnt=vcnt,block=block,width=width))
   self.packs[str(width)]+=1
  heads=[];prev=-1
  for i,r in enumerate(rows):
   if r['kind']==2:
    assert prev>=0
    if r['slot']+1!=r['vcnt']:assert r['lo']==i-prev
    else:
     # Final pack slot contains forward distance. Check against actual next head.
     nexthead=next((j for j in range(i+1,count)if rows[j]['kind']!=2),count);assert r['lo']==nexthead-i,(i,r,nexthead)
   else:
    logical=i*self.bl+r['lo'];assert logical<=n['size'] and (not heads or logical>heads[-1][0]);heads.append((logical,r['block'],r['kind']));prev=i
  assert heads[0][0]==0;out=bytearray();spans=[]
  for j,(at,block,kind)in enumerate(heads):
   end=heads[j+1][0]if j+1<len(heads)else n['size'];length=end-at
   if not length:assert end==n['size'];continue
   raw=self.rd(block*self.bl,self.bl)
   if kind==0:assert length<=self.bl;data=raw[:length];margin=0
   else:
    margin=len(raw)-len(raw.lstrip(b'\0'));assert margin<len(raw)
    enc=raw[margin:];buf=ctypes.create_string_buffer(length);got=decode(enc,buf,len(enc),length);assert got==length,(n['nid'],j,got,length,margin);data=buf.raw
   out.extend(data);spans.append(dict(logical=at,length=length,physical=block*self.bl,margin=margin,encoded=self.bl-margin,kind=kind,sha=sha(data)))
  assert len(out)==n['size'];self.encoded[n['nid']]=spans;return bytes(out)
p=root/'lz4-1.img';v=Compact(p);result=v.report();result.update(wire_sha=sha(p.read_bytes()),pcluster_count=sum(len(a)for a in v.encoded.values()),packed_index_counts=v.packs,nonzero_padding_clusters=sum(x['margin']>0 for a in v.encoded.values()for x in a),max_margin=max(x['margin']for a in v.encoded.values()for x in a),max_decoded=max(x['length']for a in v.encoded.values()for x in a),selected_clusters={r['path']:v.encoded[r['nid']] for r in result['selected'] if r['nid'] in v.encoded and r['path'] in ('repeat.bin','large.bin')})
print(json.dumps(result,indent=2,ensure_ascii=False))
