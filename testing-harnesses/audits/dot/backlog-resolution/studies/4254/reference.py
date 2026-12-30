import collections,hashlib,json,pathlib,sys,time,zlib,numpy as np
root=pathlib.Path(sys.argv[1]);files=json.loads(pathlib.Path('studies/4252/out/result.json').read_text());out=[]
def sha(b):return hashlib.sha256(b).hexdigest()
# Fixed workload families before observing results: standard adjusted light
# curve fields, raw aperture+background, and centroids/other metadata.
families=[[0,2,7,8,9],[1,3,4,5,6],list(range(10,20))]
shapes={'lightcurve':[0,7,9],'photometry':[0,2,3,4,7,8,9],'centroids':[0,10,12,14,16,19],'all':list(range(20))}
for f in files:
 b=(root/f['file']).read_bytes();assert sha(b)==f['sha'];n,rb,off=f['rows'],f['rowBytes'],f['dataOffset']
 raw=np.frombuffer(b,dtype='u1',offset=off,count=n*rb).reshape(n,rb);cols=f['columns']
 sels={}
 rng=np.random.default_rng(4254)
 for mode,num in [('tiny',32),('window',256),('large-window',4096),('random',64),('full',n)]:
  if mode=='random':ords=np.sort(rng.choice(n,size=num,replace=False))
  elif mode=='full':ords=np.arange(n)
  else:ords=np.arange((n-num)//2,(n-num)//2+num)
  for label,cs in shapes.items():
   expected=b''.join(raw[ords,c['offset']:c['offset']+c['width']].tobytes() for c in [cols[j] for j in cs])
   sels[(mode,label)]=(ords,cs,sha(expected),len(expected))
 arms=[]
 for group in (128,512,4096,16384):
  for layout in ('row','column','family'):
   fields=[list(range(20))] if layout=='row' else [[i] for i in range(20)] if layout=='column' else families
   groups=[];rebuild=np.empty_like(raw);start=time.perf_counter_ns();zbytes=0;descs=0
   for a in range(0,n,group):
    part=raw[a:a+group];streams=[]
    for field in fields:
     plain=part.tobytes() if layout=='row' else b''.join(part[:,cols[j]['offset']:cols[j]['offset']+cols[j]['width']].tobytes() for j in field)
     packed=zlib.compress(plain,3);decoded=zlib.decompress(packed);assert decoded==plain
     if layout=='row':rebuild[a:a+len(part)]=np.frombuffer(decoded,dtype='u1').reshape(len(part),rb)
     else:
      pos=0
      for j in field:
       c=cols[j];w=c['width'];rebuild[a:a+len(part),c['offset']:c['offset']+w]=np.frombuffer(decoded[pos:pos+len(part)*w],dtype='u1').reshape(len(part),w);pos+=len(part)*w
      assert pos==len(decoded)
     streams.append((field,packed,len(decoded)));zbytes+=len(packed);descs+=1
    groups.append(streams)
   build=time.perf_counter_ns()-start
   assert sha(b[:off]+rebuild.tobytes()+b[off+n*rb:])==f['sha']
   results=[]
   for (mode,label),(ordinals,selected,expected,outBytes) in sels.items():
    runs,starts=np.unique(ordinals//group,return_index=True);ends=list(starts[1:])+[len(ordinals)];local=[(int(k),ordinals[a:b]-int(k)*group) for k,a,b in zip(runs,starts,ends)];demand=plain=0;cache={}
    start=time.perf_counter_ns()
    for k in runs:
     a=int(k)*group;ln=min(group,n-a)
     for field,packed,length in groups[int(k)]:
      if not set(field).intersection(selected):continue
      decoded=zlib.decompress(packed);assert len(decoded)==length;demand+=len(packed);plain+=length
      if layout=='row':
       arr=np.frombuffer(decoded,dtype='u1').reshape(ln,rb)
       for j in selected:
        c=cols[j];cache[int(k),j]=arr[:,c['offset']:c['offset']+c['width']]
      else:
       pos=0
       for j in field:
        c=cols[j];w=c['width'];arr=np.frombuffer(decoded[pos:pos+ln*w],dtype='u1').reshape(ln,w);pos+=ln*w
        if j in selected:cache[int(k),j]=arr
    # Preserve caller column-major selection order and original row order.
    digest=hashlib.sha256()
    for j in selected:
     for k,idx in local:
      digest.update(cache[k,j][idx].tobytes())
    assert digest.hexdigest()==expected,(f['file'],group,layout,mode,label)
    results.append(dict(mode=mode,columns=label,outputBytes=outBytes,compressedBytes=demand,decodedBytes=plain,queryNS=time.perf_counter_ns()-start))
   arms.append(dict(group=group,layout=layout,wireBytes=zbytes,descriptors=descs,charged=zbytes+40*descs+len(b)-n*rb,buildNS=build,queries=results))
 out.append(dict(file=f['file'],sha=f['sha'],rows=n,rawBytes=n*rb,arms=arms))
print(json.dumps(out,separators=(',',':')))
