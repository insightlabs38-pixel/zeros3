import pathlib,json,hashlib,struct,random,blosc2
p=pathlib.Path(__file__).parent;d=pathlib.Path('/workspace/scratch/59970b1bf780/zs-blosc-vl2590');d.mkdir(exist_ok=True)
sha=lambda b:hashlib.sha256(b).hexdigest()
sources=[]
for r in json.loads((p.parent/'2514/fresh.json').read_text()):
 for stage in ['old','new']:
  x=r[stage];f=pathlib.Path(x['path']);assert sha(f.read_bytes())==x['sha'];sources.append((r['name']+'-'+stage,f,False))
lines=pathlib.Path('/tmp/zs-base235/zeros3.go').read_text().splitlines()
records=[dict(line=i,text=lines[i])for i in range(90000,90773)]
for codec,sparse in [(blosc2.Codec.BLOSCLZ,False),(blosc2.Codec.ZLIB,False),(blosc2.Codec.LZ4,True),(blosc2.Codec.ZSTD,True)]:
 name=codec.name.lower()+('-sparse' if sparse else '-contiguous');f=d/name
 x=blosc2.BatchArray(items_per_block=17,serializer='msgpack',urlpath=str(f),mode='w',contiguous=not sparse,cparams=blosc2.CParams(codec=codec,clevel=3,typesize=1,nthreads=1,use_dict=False,filters=[blosc2.Filter.NOFILTER]*6))
 for i in range(0,len(records),113):x.append(records[i:i+113])
 del x;sources.append((name,f,sparse))
rows=[]
for name,f,sparse in sources:
 a=blosc2.open(str(f),mode='r',deserialize='safe')
 meta=f/'chunks.b2frame' if sparse else f;b=meta.read_bytes();h=struct.unpack_from('>I',b,11)[0];data=struct.unpack_from('>Q',b,39)[0];i=h if sparse else h+data;tr=struct.unpack_from('>I',b,len(b)-22)[0];n=struct.unpack_from('<I',b,i+12)[0];assert i+n==len(b)-tr
 dec=blosc2.decompress2(b[i:i+n]);off=list(struct.unpack('<'+'Q'*(len(dec)//8),dec));assert len(off)==len(a)
 selected=sorted(set(range(len(off))) if len(off)<=12 else {0,1,len(off)//2,len(off)-2,len(off)-1,*random.Random(2590).sample(range(len(off)),6)})
 queries=[];compressed=raw=0
 for j in selected:
  ch=a.schunk.get_chunk(j);assert ch[0]==6 and ch[30]&1;plain,nb,cb=struct.unpack_from('<III',ch,4);assert cb==len(ch)
  starts=list(struct.unpack_from('<'+'I'*nb,ch,32));ordered=sorted(starts);ends={x:(ordered[i+1]if i+1<len(ordered)else cb)for i,x in enumerate(ordered)}
  for k,at in enumerate(starts):
   data=a.schunk.get_vlblock(j,k)
   expected=struct.unpack_from('<I',ch,at)[0];assert expected==len(data)
   n=ends[at]-at-4
   if n==expected:raw+=1
   else:compressed+=1
   queries.append(dict(chunk=j,block=k,sha=sha(data),plain=len(data),encoded=n,headerSHA=sha(ch[:32])))
 files={}
 if sparse:
  for f1 in sorted(f.rglob('*')):
   if f1.is_file():rawdata=f1.read_bytes();files[f1.relative_to(f).as_posix()]=dict(sha=sha(rawdata),bytes=len(rawdata))
 else:files[f.name]=dict(sha=sha(b),bytes=len(b))
 print(name,'chunks',len(off),'selected blocks',len(queries),'raw',raw,'compressed',compressed,'frame metadata',h,'codec',a.schunk.cparams.codec)
 rows.append(dict(name=name,path=str(f),sparse=sparse,files=files,offsets=off,queries=queries,serializer=a.schunk.meta['batcharray']['serializer']))
(p/'fixtures.json').write_text(json.dumps(rows,indent=1)+'\n')
print('actual source stages',len(rows),'selected blocks',sum(len(r['queries'])for r in rows))
