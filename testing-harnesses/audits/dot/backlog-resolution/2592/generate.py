import pathlib,json,hashlib,struct,blosc2,msgpack
p=pathlib.Path(__file__).parent;sha=lambda b:hashlib.sha256(b).hexdigest()
rows=json.loads((p.parent/'2590/fixtures.json').read_text());out=[]
for f in rows:
 path=pathlib.Path(f['path']);a=blosc2.open(str(path),mode='r',deserialize='safe');meta=path/'chunks.b2frame' if f['sparse'] else path
 with meta.open('rb') as r:head=r.read(94);hl=struct.unpack_from('>I',head,11)[0];r.seek(0);h=r.read(hl)
 mapend=87+struct.unpack_from('>H',h,89)[0];u=msgpack.Unpacker(raw=False);u.feed(h[91:mapend]);count=u.read_map_header();layers={}
 for i in range(count):name=u.unpack();layers[name]=u.unpack()
 at=layers['batcharray'];assert h[at]==0xc6;length=struct.unpack_from('>I',h,at+1)[0];raw=h[at+5:at+5+length];m=msgpack.unpackb(raw,raw=False);assert m==a.schunk.meta['batcharray'] and m['serializer']==f['serializer']
 itemQueries=[]
 if m['serializer']=='msgpack':
  for q in f['queries']:
   rawblock=a.schunk.get_vlblock(q['chunk'],q['block']);assert sha(rawblock)==q['sha']
   u=msgpack.Unpacker(raw=False,strict_map_key=False);u.feed(rawblock);n=u.read_array_header();assert 0<n<=m['items_per_block']
   wanted={0,n//2,n-1}
   for j in range(n):
    start=u.tell();u.skip();end=u.tell()
    if j in wanted:item=rawblock[start:end];itemQueries.append(dict(chunk=q['chunk'],block=q['block'],item=j,count=n,bytes=len(item),sha=sha(item)))
   assert u.tell()==len(rawblock)
 print(f['name'],'serializer',m['serializer'],'items per block',m['items_per_block'],'metadata bytes',length,'raw item selections',len(itemQueries))
 out.append(dict(name=f['name'],path=f['path'],metadataSHA=sha(raw),serializer=m['serializer'],itemsPerBlock=m['items_per_block'],version=m['version'],itemQueries=itemQueries))
(p/'fixtures.json').write_text(json.dumps(out,indent=1)+'\n')
print('actual metadata sources',len(out),'raw item selects',sum(len(r['itemQueries'])for r in out))
