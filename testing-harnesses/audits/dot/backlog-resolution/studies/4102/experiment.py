import pathlib,sys,gzip,hashlib,json,struct,collections,random
import pysam
def sha(b):return hashlib.sha256(b).hexdigest()
def bgzf(b):
 p=0;logical=0;blocks=[];plain=bytearray()
 while p<len(b):
  assert b[p:p+4]==b'\x1f\x8b\x08\x04';xlen=int.from_bytes(b[p+10:p+12],'little');q=p+12;z=q+xlen;n=None
  while q<z:
   k=b[q:q+2];l=int.from_bytes(b[q+2:q+4],'little');q+=4;assert q+l<=z
   if k==b'BC':assert l==2;n=int.from_bytes(b[q:q+2],'little')+1
   q+=l
  assert q==z and n is not None and p+n<=len(b);v=gzip.decompress(b[p:p+n]);assert len(v)<=65536
  blocks.append((p,p+n,logical,logical+len(v)));plain.extend(v);logical+=len(v);p+=n
 return bytes(plain),blocks
class Cursor:
 def __init__(self,b):self.b=b;self.p=0
 def take(self,n):assert n>=0 and self.p+n<=len(self.b);v=self.b[self.p:self.p+n];self.p+=n;return v
 def i(self):return struct.unpack('<i',self.take(4))[0]
 def u32(self):return struct.unpack('<I',self.take(4))[0]
 def u64(self):return struct.unpack('<Q',self.take(8))[0]
def tbi(b):
 r=Cursor(b);assert r.take(4)==b'TBI\x01';n,fmt,cs,cb,ce,meta,skip,ln=[r.i()for _ in range(8)];assert (fmt,cs,cb,ce,meta,skip)==(0,1,4,5,35,0)
 names=r.take(ln).split(b'\0');assert names[-1]==b'' and len(names)==n+1;index={}
 for name in names[:-1]:
  bins={};bc=r.i();assert bc>=0
  for _ in range(bc):
   k=r.u32();nc=r.i();assert nc>=0 and k not in bins;bins[k]=[(r.u64(),r.u64())for _ in range(nc)]
  ni=r.i();assert ni>=0;linear=[r.u64()for _ in range(ni)];index[name]=(bins,linear)
 if r.p<len(b):assert r.u64()==0
 assert r.p==len(b);return index
def overlapping_bins(a,z):
 z-=1;out=[0]
 for s,k in [(26,1),(23,9),(20,73),(17,585),(14,4681)]:out.extend(range(k+(a>>s),k+(z>>s)+1))
 return out
def main(root,src):
 root=pathlib.Path(root);root.mkdir(exist_ok=True);p=pathlib.Path(src);assert sha(p.read_bytes())=='a1a91750fed158c1273c1a012fb0aa6ab72b20a864f97b8bf7c02b79860499fa'
 rows=[]
 with gzip.open(p,'rb')as f:
  for i,l in enumerate(f):
   if l.startswith(b'#'):continue
   v=l.rstrip(b'\n').split(b'\t');assert len(v)==9;a,z=int(v[3])-1,int(v[4]);assert 0<=a<z<1<<29;rows.append((v[0],a,z,i,l.rstrip(b'\n')))
 rows.sort();lines=[line for c,a,z,i,line in rows];data=b'\n'.join(lines)+b'\n';bed=root/'intervals.gtf';bed.write_bytes(data);compressed=root/'intervals.gtf.gz';pysam.tabix_compress(str(bed),str(compressed),force=True);pysam.tabix_index(str(compressed),preset='gff',force=True)
 b=compressed.read_bytes();idx=(root/'intervals.gtf.gz.tbi').read_bytes();plain,blocks=bgzf(b);assert plain==data;ib,iblocks=bgzf(idx);assert gzip.decompress(idx)==ib;index=tbi(ib);directory={p:(l,h)for p,z,l,h in blocks};directory[len(b)]=(len(data),len(data))
 def vo(v):
  p,z=v>>16,v&65535;l,h=directory[p];assert z<=h-l;return l+z
 byRef=collections.defaultdict(list)
 for r,l in zip(rows,lines):byRef[r[0]].append((r[1],r[2],l))
 assert set(index)==set(byRef)
 rng=random.Random(4097);cases=[];names=sorted(byRef,key=lambda k:(-len(byRef[k]),k))[:6]
 with pysam.TabixFile(str(compressed))as reader:
  for c in names:
   rr=byRef[c];maxEnd=max(z for a,z,l in rr)
   for i in range(24):
    a=rng.randrange(maxEnd);w=[1,16384,65536,1<<20][i%4];z=min(maxEnd,a+w)
    if i==0:a=rr[0][0];z=a+1
    if i==1:a=max(0,rr[-1][0]-1);z=rr[-1][0]+1
    wanted=[l for aa,zz,l in rr if aa<z and zz>a];got=[v.encode()for v in reader.fetch(c.decode(),a,z)];assert got==wanted
    bins,linear=index[c];cand=[x for k in overlapping_bins(a,z)for x in bins.get(k,[])]
    for useLinear in (False,True):
     minimum=linear[a>>14]if useLinear and a>>14<len(linear)else 0;ranges=sorted((vo(max(lo,minimum)),vo(hi))for lo,hi in cand if hi>minimum);merged=[]
     for lo,hi in ranges:
      assert lo<=hi
      if merged and lo<=merged[-1][1]:merged[-1][1]=max(merged[-1][1],hi)
      else:merged.append([lo,hi])
     found=[];hits=set()
     for lo,hi in merged:
      assert lo==0 or data[lo-1:lo]==b'\n';assert hi==len(data)or data[hi-1:hi]==b'\n'
      for k,l in enumerate(data[lo:hi].splitlines()):
       v=l.split(b'\t');assert len(v)==9;seq=v[0];aa=int(v[3])-1;zz=int(v[4])
       if seq==c and aa<z and zz>a:found.append(l)
      hits.update(j for j,(p,q,l,h)in enumerate(blocks)if l<hi and h>lo)
     assert found==wanted,(c,a,z,useLinear,len(found),len(wanted))
     cases.append({'reference':c.decode(),'start':a,'end':z,'linear':useLinear,'rows':len(found),'sha':sha(b'\n'.join(found)+(b'\n'if found else b'')),'virtualRanges':len(merged),'logicalCandidateBytes':sum(hi-lo for lo,hi in merged),'compressedBlockBytes':sum(blocks[j][1]-blocks[j][0]for j in hits),'blocks':len(hits)})
 print(json.dumps({'pysam':pysam.__version__,'sourceSHA':sha(p.read_bytes()),'records':len(rows),'references':len(index),'plainBytes':len(data),'plainSHA':sha(data),'bgzfBytes':len(b),'bgzfSHA':sha(b),'indexBytes':len(idx),'indexSHA':sha(idx),'bgzfBlocks':len(blocks),'cases':cases},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1],sys.argv[2])
