import sys,pathlib,json,hashlib,importlib.util
import pyarrow as pa,pyarrow.parquet as pq
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('orc3996',base/'3996/experiment.py');m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
def byte_rle(raw):
 p=0;out=bytearray()
 while p<len(raw):
  h=raw[p];p+=1
  if h<128:
   assert p<len(raw);out.extend(bytes([raw[p]])*(h+3));p+=1
  else:
   n=256-h;assert p+n<=len(raw);out.extend(raw[p:p+n]);p+=n
 return bytes(out)
def valid_bits(raw):
 return [bool(b&(1<<(7-j)))for b in raw for j in range(8)]
def packed(fields,id):
 out=[]
 for b in fields.get(id,[]):
  if isinstance(b,int):out.append(b)
  else:
   p=0
   while p<len(b):v,p=m.varint(b,p);out.append(v)
 return out
def chunks(raw,kind,block):
 if kind==0:return raw,[(0,len(raw),0,len(raw))]
 p=0;logical=0;out=[];geometry=[]
 while p<len(raw):
  start=p;assert p+3<=len(raw);h=int.from_bytes(raw[p:p+3],'little');p+=3;ln=h>>1;assert ln and p+ln<=len(raw)
  exact=raw[start:p+ln];q,n,_=m.decode(exact,kind,block);assert n==1
  p+=ln;geometry.append((start,p,logical,logical+len(q)));out.append(q);logical+=len(q)
 return b''.join(out),geometry
def offset(positions,kind,geometry,total,physical):
 if kind==0:
  x=positions[0];assert 0<=x<=total;return x,1
 p,q=positions[:2]
 if p==physical:assert q==0;return total,2
 a=next((a for a in geometry if a[0]==p),None);assert a is not None and q<=a[3]-a[2],(positions,a)
 return a[2]+q,2
def main(root):
 t=pq.read_table(base/'3947/out/observations-derived.parquet')
 rec=json.load(open(base/'3996/out/result.json'));out=[]
 for f in rec['files']:
  path=root/f"{f['stripeTarget']}-{f['codec']}.orc";b=path.read_bytes();assert m.sha(b)==f['sha']
  kind,block=f['compression'],f['compressionBlock'];row=0;checks=0;values=0;groups=0;nullChecks=0;dataSelected=0;dataFull=0;indexBytes=0;presentBytes=0;encodedDataBytes=0
  for st in f['stripes']:
   count=st['rows'];streams={(a[0],a[1]):a for a in st['streams']}
   for col in range(1,len(t.column_names)+1):
    a=t.column(col-1).slice(row,count);expected,valid=m.bits(a);width=4 if pa.types.is_float32(a.type) else 8
    def get(k):
     z=streams.get((k,col))
     if not z:return b'',[],0,False
     raw=b[z[2]:z[2]+z[3]];plain,geom=chunks(raw,kind,block);assert m.sha(plain)==z[-1]
     return plain,geom,len(raw),True
    present,pg,ps,hasp=get(0);data,dg,ds,hasd=get(1);index,ig,isz,hasi=get(6)
    if hasp:
     pb=byte_rle(present);bits=valid_bits(pb);assert len(bits)>=count and len(bits)-count<8;assert bits[:count]==valid
    else:assert all(valid)
    nullChecks+=count;assert data==expected
    assert hasi
    entries=m.fields(index).get(1,[]);assert len(entries)==(count+4095)//4096
    indexBytes+=isz;presentBytes+=ps;encodedDataBytes+=ds
    prefix=[0]
    for x in valid:prefix.append(prefix[-1]+int(x))
    for j,entry in enumerate(entries):
     start=j*4096;stop=min(start+4096,count);positions=packed(m.fields(entry),1);p=0
     if hasp:
      off,k=offset(positions,kind,pg,len(present),ps);p+=k
      consumed,bit=positions[p:p+2];p+=2
      assert 0<=bit<8
      decoded=byte_rle(present[off:]);bits=valid_bits(decoded);skip=consumed*8+bit
      assert bits[skip:skip+stop-start]==valid[start:stop],(path.name,col,j,positions)
     if hasd:
      doff,k=offset(positions[p:],kind,dg,len(data),ds);p+=k
     else:doff=0
     assert p==len(positions),(path.name,col,j,positions,p)
     lo,hi=prefix[start]*width,prefix[stop]*width
     assert doff==lo,(path.name,col,j,doff,lo)
     assert data[lo:hi]==expected[lo:hi];groups+=1;checks+=len(positions);values+=(hi-lo)//width
     selected=(hi-lo) if kind==0 else sum(q-p for p,q,l,h in dg if l<hi and h>lo)
     dataSelected+=selected;dataFull+=ds
   row+=count
  assert row==len(t)
  out.append({'file':path.name,'rows':row,'floatNullChecks':nullChecks,'rowGroups':groups,'positionFields':checks,'values':values,'repeatedScopedDataBytes':dataSelected,'repeatedFullStreamDataBytes':dataFull,'allIndexBytes':indexBytes,'allPresentBytes':presentBytes,'allDataStreamBytes':encodedDataBytes})
 print(json.dumps({'files':out},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(pathlib.Path(sys.argv[1]))
