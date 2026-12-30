import pathlib,sys,json,struct,hashlib,importlib.util
import pymseed
root=pathlib.Path(__file__).parents[1]
def mod(name,path):
 s=importlib.util.spec_from_file_location(name,path);m=importlib.util.module_from_spec(s);s.loader.exec_module(m);return m
phys=mod('physical',root/'4326/reference.py');steim=mod('steim',root/'4328/steim_reference.py');recipe=mod('recipe',root/'4333/reference.py')
base=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);rows=[];sha=lambda b:hashlib.sha256(b).hexdigest()
for name in ['reference-sinusoid-steim1.mseed3','reference-sinusoid-steim2.mseed3']:
 original=(base/name).read_bytes();r,h,wire=next(phys.records(original));raw,stats=steim.decode(wire,r['samples'],r['encoding']);enc=r['encoding']
 for kind in ['link','opaque','tail']:
  new=bytearray(original);payload=bytearray(wire);expected=raw[:]
  if kind=='link':
   words=struct.unpack_from('>16I',payload);word=next(i for i in range(3,16) if (words[0]>>(30-2*i))&3)
   v=words[word];code=(words[0]>>(30-2*word))&3;n,bits,hi=recipe.form(code,v,enc)
   shift=(n-1)*bits;mask=((1<<bits)-1)<<shift;changed=(v&~mask)|(1<<shift);struct.pack_into('>I',payload,word*4,changed)
  elif kind=='opaque':
   found=None
   for off in range(0,len(payload),64):
    w=struct.unpack_from('>16I',payload,off)
    for i in range(3 if off==0 else 1,16):
     if ((w[0]>>(30-2*i))&3)==0 and w[i]==0:found=off+i*4;break
    if found is not None:break
   assert found is not None
   struct.pack_into('>I',payload,found,0x01020304)
  else:
   expected=raw[:-3];struct.pack_into('<I',new,24,len(expected));struct.pack_into('>i',payload,8,expected[-1])
  new[r['payloadOffset']:r['payloadOffset']+r['payloadBytes']]=payload
  new[28:32]=b'\0'*4;struct.pack_into('<I',new,28,phys.crc(new))
  got,_,body=next(phys.records(new));a,st=steim.decode(body,got['samples'],enc);assert a==expected
  fn=name.replace('.mseed3','')+'-'+kind+'.mseed3';p=out/fn;p.write_bytes(new)
  with pymseed.MS3RecordReader(p,unpack_data=True,validate_crc=True) as reader:
   x=reader.read();assert x.samplecnt==len(expected) and x.np_datasamples.tolist()==expected
  plan,tail,opaque=recipe.make_recipe(body,a,enc);assert recipe.rebuild(plan,a)==body
  rows.append(dict(file=fn,source=name,sourceSHA=sha(original),derivedSHA=sha(new),payloadSHA=sha(body),rawSHA=sha(struct.pack('<'+'i'*len(a),*a)),recipeSHA=sha(plan),recipeBytes=len(plan),rawBytes=4*len(a),wireBytes=len(body),payloadOffset=got['payloadOffset'],samples=got['samples'],encoding=enc,kind=kind,firstDifference=st['firstDifference'],tailDiffs=tail,nonzeroOpaqueWords=opaque))
print(json.dumps(rows,separators=(',',':')))
