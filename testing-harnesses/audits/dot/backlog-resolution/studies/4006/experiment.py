import sys,pathlib,json,importlib.util
import pyarrow as pa,pyarrow.parquet as pq,pyorc
base=pathlib.Path(__file__).resolve().parent.parent
def load(name,path):
 s=importlib.util.spec_from_file_location(name,path);m=importlib.util.module_from_spec(s);s.loader.exec_module(m);return m
m=load('orc3996',base/'3996/experiment.py');r=load('seek3998',base/'3998/experiment.py')
def main(root):
 t=pq.read_table(base/'3947/out/observations-derived.parquet')
 names=t.column_names;schema='struct<'+','.join(f'{name}:'+('float'if pa.types.is_float32(t.schema.field(name).type)else 'double')for name in names)+'>'
 rows=[tuple(v[name] for name in names)for v in t.to_pylist()];files=[]
 for codec,kind in [('uncompressed',pyorc.CompressionKind.NONE),('zlib',pyorc.CompressionKind.ZLIB),('zstd',pyorc.CompressionKind.ZSTD)]:
  p=root/f'pyorc-{codec}.orc'
  with open(p,'wb')as fd:
   with pyorc.Writer(fd,schema,stripe_size=1048576,batch_size=1024,row_index_stride=4096,compression=kind,compression_block_size=65536)as w:w.writerows(rows)
  with open(p,'rb')as fd:
   rr=pyorc.Reader(fd);assert rr.row_index_stride==4096 and list(rr)==rows
  f=m.inspect(p,t);raw=p.read_bytes();kind=f['compression'];block=f['compressionBlock'];row=groups=checks=values=selected=full=0
  for st in f['stripes']:
   count=st['rows'];streams={(a[0],a[1]):a for a in st['streams']}
   for col in range(1,len(names)+1):
    a=t.column(col-1).slice(row,count);expected,valid=m.bits(a);width=4 if pa.types.is_float32(a.type)else 8
    def get(k):
     z=streams.get((k,col))
     if not z:return b'',[],0,False
     b=raw[z[2]:z[2]+z[3]];q,g=r.chunks(b,kind,block);assert m.sha(q)==z[-1];return q,g,len(b),True
    present,pg,ps,hasp=get(0);data,dg,ds,hasd=get(1);index,ig,isz,hasi=get(6)
    assert hasi and data==expected
    if hasp:assert r.valid_bits(r.byte_rle(present))[:count]==valid
    else:assert all(valid)
    prefix=[0]
    for x in valid:prefix.append(prefix[-1]+int(x))
    entries=m.fields(index).get(1,[]);assert len(entries)==(count+4095)//4096
    for j,entry in enumerate(entries):
     start=j*4096;stop=min(start+4096,count);pos=r.packed(m.fields(entry),1);at=0
     if hasp:
      off,k=r.offset(pos,kind,pg,len(present),ps);at+=k;consumed,bit=pos[at:at+2];at+=2
      tail=r.valid_bits(r.byte_rle(present[off:]));skip=consumed*8+bit;assert 0<=bit<8 and tail[skip:skip+stop-start]==valid[start:stop]
     if hasd:doff,k=r.offset(pos[at:],kind,dg,len(data),ds);at+=k
     else:doff=0
     lo,hi=prefix[start]*width,prefix[stop]*width;assert at==len(pos) and doff==lo and data[lo:hi]==expected[lo:hi]
     selected+=(hi-lo)if kind==0 else sum(q-p for p,q,l,h in dg if l<hi and h>lo)
     full+=ds;groups+=1;checks+=len(pos);values+=(hi-lo)//width
   row+=count
  assert row==len(t)
  files.append({'codec':codec,'sha':f['sha'],'bytes':f['bytes'],'stripes':len(f['stripes']),'groups':groups,'positions':checks,'nonNullValues':values,'scopedDataBytes':selected,'fullDataBytes':full,'nullChecks':row*len(names)})
 print(json.dumps({'pyorc':pyorc.__version__,'orcVersion':pyorc.orc_version,'pyarrow':pa.__version__,'files':files},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(pathlib.Path(sys.argv[1]))
