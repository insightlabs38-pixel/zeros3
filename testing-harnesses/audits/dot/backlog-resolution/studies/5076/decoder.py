import struct,math
class Unsupported(Exception):pass
def check(x,why):
 if not x:raise ValueError(why)
def u(b,i,w):
 check(i>=0 and w>=1 and i+w<=len(b),'integer geometry')
 return int.from_bytes(b[i:i+w],'little')
def metadata(b):
 check(len(b)>=3 and b[0]&15==1,'metadata version/length')
 w=(b[0]>>6)+1;count=u(b,1,w)
 check(count<=(len(b)-1-w)//w-1,'metadata offset count')
 p=1+w;off=[u(b,p+i*w,w) for i in range(count+1)];p+=(count+1)*w
 check(off[0]==0 and off[-1]==len(b)-p and all(x<=y for x,y in zip(off,off[1:])),'metadata offsets')
 keys=[b[p+a:p+z].decode('utf8') for a,z in zip(off,off[1:])]
 if b[0]&16:check(all(a.encode()<z.encode() for a,z in zip(keys,keys[1:])),'sorted dictionary')
 return keys
def value(b,keys,stats,depth=0):
 check(b and depth<=128,'empty or excessive reference recursion')
 stats['nodes']+=1;stats['max_depth']=max(stats['max_depth'],depth)
 k=b[0]&3;h=b[0]>>2;data=b[1:]
 if k==1:
  check(len(data)==h,'short string length');return {'t':'string','v':data.decode('utf8')}
 if k==0:
  if h<=2:
   check(not data,'zero-byte primitive');return {'t':['variant-null','true','false'][h]}
  if h in (3,4,5,6):
   w={3:1,4:2,5:4,6:8}[h];check(len(data)==w,'integer extent');return {'t':'int','width':w,'v':str(int.from_bytes(data,'little',signed=True))}
  if h in (7,14):
   w=8 if h==7 else 4;check(len(data)==w,'float extent');v=struct.unpack('<d' if w==8 else '<f',data)[0]
   return {'t':'float','width':w,'bits':data.hex(),'v':str(v)}
  if h in (8,9,10):
   w={8:4,9:8,10:16}[h];check(len(data)==w+1 and data[0]<=38,'decimal extent/scale')
   n=int.from_bytes(data[1:],'little',signed=True);return {'t':'decimal','width':w,'scale':data[0],'unscaled':str(n)}
  if h in (11,12,13,17,18,19):
   w=4 if h==11 else 8;check(len(data)==w,'temporal extent')
   return {'t':{11:'date-days',12:'timestamp-micros',13:'timestamp-ntz-micros',17:'time-micros',18:'timestamp-nanos',19:'timestamp-ntz-nanos'}[h],'v':str(int.from_bytes(data,'little',signed=True))}
  if h in (15,16):
   check(len(data)>=4 and u(data,0,4)==len(data)-4,'long primitive extent')
   return {'t':'binary','hex':data[4:].hex()} if h==15 else {'t':'string','v':data[4:].decode('utf8')}
  if h==20:
   check(len(data)==16,'uuid extent');return {'t':'uuid','hex':data.hex()}
  raise Unsupported('primitive '+str(h))
 w=(h&3)+1;wide=bool(h&(16 if k==2 else 4));nw=4 if wide else 1
 count=u(data,0,nw);p=nw
 if k==2:
  iw=((h>>2)&3)+1
  check(count<=(len(data)-p)//(iw+w),'object count')
  ids=[u(data,p+i*iw,iw) for i in range(count)];p+=count*iw
  check(all(i<len(keys) for i in ids),'dictionary index')
  names=[keys[i] for i in ids];check(len(set(names))==count,'duplicate object names')
  if any(a.encode()>=z.encode() for a,z in zip(names,names[1:])):stats['noncanonical_object_order']+=1
 else:
  check(count<=(len(data)-p)//w,'array count')
 off=[u(data,p+i*w,w) for i in range(count+1)];p+=(count+1)*w
 end=off[-1];check(end==len(data)-p,'container exact extent')
 if count==0:check(end==0,'empty container extent');return {'t':'object' if k==2 else 'array','v':{} if k==2 else []}
 check(all(0<=x<end for x in off[:-1]) and len(set(off[:-1]))==count,'container positions')
 if any(a>z for a,z in zip(off[:-1],off[1:-1])):stats['nonmonotonic_object' if k==2 else 'nonmonotonic_array']+=1
 physical=sorted(off[:-1]);check(physical[0]==0,'container prefix')
 ends=dict(zip(physical,physical[1:]+[end]))
 vals=[value(data[p+x:p+ends[x]],keys,stats,depth+1) for x in off[:-1]]
 return {'t':'object','v':dict(zip(names,vals))} if k==2 else {'t':'array','v':vals}
def variant(m,v):
 keys=metadata(m);stats=dict(nodes=0,max_depth=0,noncanonical_object_order=0,nonmonotonic_object=0,nonmonotonic_array=0,duplicate_dictionary=len(keys)-len(set(keys)))
 x=value(v,keys,stats)
 return x,stats
