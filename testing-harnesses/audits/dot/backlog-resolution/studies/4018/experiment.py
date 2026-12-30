import pathlib,sys,json,struct,importlib.util
import pyorc,pyarrow as pa,pyarrow.parquet as pq
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('java4007',base/'4007/experiment.py');j=importlib.util.module_from_spec(spec);spec.loader.exec_module(j)
m=j.m
spec=importlib.util.spec_from_file_location('seek3998',base/'3998/experiment.py');s=importlib.util.module_from_spec(spec);spec.loader.exec_module(s)
def chunks(raw,kind,block):
 if kind==0:return raw,[(0,len(raw),0,len(raw))]
 p=0;logical=0;out=[];geometry=[]
 while p<len(raw):
  start=p;assert p+3<=len(raw);h=int.from_bytes(raw[p:p+3],'little');p+=3;ln=h>>1;assert ln and p+ln<=len(raw)
  q,n,_=j.decode(raw[start:p+ln],kind,block);assert n==1
  p+=ln;geometry.append((start,p,logical,logical+len(q)));out.append(q);logical+=len(q)
 return b''.join(out),geometry
def inspect(path):
 b=path.read_bytes();f=j.inspect(path);kind,block=f['compression'],f['compressionBlock'];stride=f['rowIndexStride'];ps=m.fields(b[len(b)-1-b[-1]:-1]);end=len(b)-1-b[-1];ft=m.fields(j.decode(b[end-m.one(ps,1):end],kind,block)[0]);types=[m.fields(x)for x in ft[4]];cols=s.packed(types[0],2);cases=[]
 with path.open('rb')as fd:
  r=pyorc.Reader(fd)
  for si,st in enumerate(f['stripes']):
   rows=list(r.read_stripe(si));nr=len(rows);lookup={(x[0],x[1]):x for x in st['streams']}
   for colidx,c in enumerate(cols):
    ty=m.one(types[c],1,0)
    if ty not in (5,6):continue
    width=4 if ty==5 else 8
    def get(k):
     z=lookup.get((k,c))
     if not z:return b'',[],0,False
     p,geo=chunks(b[z[2]:z[2]+z[3]],kind,block);assert m.sha(p)==z[-1];return p,geo,z[3],True
    p,pg,ps,hasp=get(0);d,dg,ds,hasd=get(1);idx,ig,isz,hasi=get(6)
    vals=[x[colidx]for x in rows];valid=[x is not None for x in vals];expected=b''.join(struct.pack('<f'if width==4 else '<d',v)for v in vals if v is not None)
    assert d==expected,(path.name,si,c,len(d),len(expected))
    if hasp:assert s.valid_bits(s.byte_rle(p))[:nr]==valid
    else:assert all(valid)
    entries=m.fields(idx).get(1,[])if hasi else []
    assert len(entries)==((nr+stride-1)//stride if stride else 0)
    for gi in range(len(entries)if stride else 1):
     first=gi*(stride or nr);last=min(first+(stride or nr),nr);lo=sum(valid[:first])*width;hi=sum(valid[:last])*width
     if stride:
      pos=s.packed(m.fields(entries[gi]),1);i=0
      if hasp:
       off,k=s.offset(pos,kind,pg,len(p),ps);i+=k;consumed,bit=pos[i:i+2];i+=2;assert len(s.byte_rle(p[:off]))+consumed==first//8 and bit==first%8
      if hasd:doff,k=s.offset(pos[i:],kind,dg,len(d),ds);i+=k;assert doff==lo
      assert i==len(pos)
     bits=bytearray((last-first+7)//8)
     for i,v in enumerate(valid[first:last]):
      if v:bits[i//8]|=1<<(7-i%8)
     cases.append({'stripe':si,'column':c,'group':gi,'first':first,'rows':last-first,'width':width,'nonNull':(hi-lo)//width,'sha':m.sha(bytes(bits)+d[lo:hi])})
 return {'file':path.name,'sha':f['sha'],'bytes':f['bytes'],'codec':kind,'stride':stride,'cases':cases,'writer':f['writer']}
def main(java,out):
 t=pq.read_table(base/'3947/out/observations-derived.parquet').slice(0,50000);names=t.column_names;schema='struct<'+','.join(f'{n}:'+('float'if pa.types.is_float32(t.schema.field(n).type)else 'double')for n in names)+'>';vals=[tuple(v[n]for n in names)for v in t.to_pylist()]
 paths=[java/'TestOrcFile.test1.orc',java/'orc-file-11-format.orc']
 for stride in (0,4096):
  p=out/f'pyorc-snappy-{stride}.orc'
  with p.open('wb')as fd:
   with pyorc.Writer(fd,schema,row_index_stride=stride,compression=pyorc.CompressionKind.SNAPPY,compression_block_size=65536,stripe_size=262144)as w:w.writerows(vals)
  with p.open('rb')as fd:assert list(pyorc.Reader(fd))==vals
  paths.append(p)
 print(json.dumps({'files':[inspect(x)for x in paths]},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(pathlib.Path(sys.argv[1]),pathlib.Path(sys.argv[2]))
