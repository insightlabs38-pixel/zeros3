import pathlib,sys,struct,hashlib,json,random,time
# Use actual 3335 physical compressed group sizes; scalable metadata-only
# fixtures repeat that observed distribution, not a claim of real 10M rows.
source=pathlib.Path('studies/3335/format.py').read_text();exec(source[:source.index('expected=[]')])
actual=build(data,64);rd=Reader(actual,digest(data.tobytes()));sizes=[(int(h),int(l))for _,h,_,l,*_ in rd.rows];assert len(sizes)==64
E=176;H=144;P=80;fmt=struct.Struct('<6Q32s')
def builddir(n,per):
 nb=(n+per-1)//per;top=bytearray();body=bytearray();pos=H+nb*P+n*E;first=0
 for pg in range(nb):
  start=pos;page=bytearray();cnt=min(per,n-first)
  for k in range(cnt):
   h,l=sizes[(first+k)%len(sizes)];row=bytearray(E);struct.pack_into('<Q',row,0,64);row[8]=4;struct.pack_into('<4Q',row,16,pos,h,pos+h,l);row[48:80]=digest(struct.pack('<Q',first+k));row[80:112]=digest(row[:80]);row[112:144]=digest(row[:112]);row[144:176]=digest(row[:144]);page+=row;pos+=h+l
  off=H+nb*P+len(body);top+=fmt.pack(first,cnt,off,len(page),start,pos,digest(page));body+=page;first+=cnt
 assert first==n
 return bytes(H)+top+body,digest(top),pos
class ReaderDir:
 def __init__(self,wire,topsha,n,per,extent):
  self.wire=wire;self.n=n;self.per=per;self.nbytes=0;nb=(n+per-1)//per;self.get(0,H);top=self.get(H,nb*P);assert digest(top)==topsha;self.pages=list(fmt.iter_unpack(top));self.open_read=self.nbytes;row=0;off=H+nb*P;dataoff=off+n*E
  for first,cnt,p,l,a,b,dg in self.pages:
   assert first==row and cnt==min(per,n-row) and p==off and l==cnt*E and a==dataoff and b>a;off+=l;row+=cnt;dataoff=b
  assert row==n and off==len(wire) and dataoff==extent
 def get(self,off,n):
  assert 0<=off<=len(self.wire) and n<=len(self.wire)-off;self.nbytes+=n;return self.wire[off:off+n]
 def page(self,i):
  first,cnt,p,l,start,end,dg=self.pages[i];b=self.get(p,l);assert digest(b)==dg;pos=start
  for k in range(cnt):
   row=b[k*E:(k+1)*E];h=struct.unpack_from('<Q',row,0)[0];a,an,c,cn=struct.unpack_from('<4Q',row,16);assert h==64 and row[8]==4 and a==pos and c==a+an and an>0 and cn>0;pos=c+cn;assert row[48:80]==digest(struct.pack('<Q',first+k))
  assert pos==end;return b
out=[]
for n in (64,15625,156250):
 for per in (32,128,512):
  wire,sha,extent=builddir(n,per);a=ReaderDir(wire,sha,n,per,extent);op=a.open_read;ix=random.Random(3341).sample(range(n),min(8,n));seen=set()
  for i in ix:
   pg=i//per
   if pg not in seen:a.page(pg);seen.add(pg)
  random8=a.nbytes;b=ReaderDir(wire,sha,n,per,extent);b.page(ix[0]//per);random1=b.nbytes;v=ReaderDir(wire,sha,n,per,extent)
  for i in range(len(v.pages)):v.page(i)
  assert v.nbytes==len(wire)
  corrupt=bytearray(wire);corrupt[a.pages[0][2]+7]^=1
  try:ReaderDir(corrupt,sha,n,per,extent).page(0)
  except AssertionError:pass
  else:raise AssertionError("bad metadata page accepted")
  out.append(dict(blocks=n,logical_rows=n*64,per_page=per,flat=H+n*E,paged=len(wire),open_read=op,one_random=random1,eight_random=random8,full=v.nbytes,actual_extent_distribution=sizes[:4],exact=True))
print(json.dumps(dict(source='actual 3335 block64 physical extent distribution, repeated metadata-only scale fixtures',models=out),indent=2))
