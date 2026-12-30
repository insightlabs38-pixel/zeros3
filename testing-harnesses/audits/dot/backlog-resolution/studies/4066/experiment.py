import pathlib,sys,json,hashlib,collections,contextlib,io,importlib.util
base=pathlib.Path(__file__).resolve().parent.parent
def load(name,p):s=importlib.util.spec_from_file_location(name,p);m=importlib.util.module_from_spec(s);s.loader.exec_module(m);return m
lz=load('compact4058',base/'4058/experiment.py');sn=load('snappy4065',base/'4065/experiment.py');j=lz.j

def main(root,jar):
 root=pathlib.Path(root);a=root/'lz';b=root/'rawsn';a.mkdir(parents=True,exist_ok=True);b.mkdir(exist_ok=True);buf=io.StringIO()
 with contextlib.redirect_stdout(buf):lz.x.main(a,pathlib.Path(jar),True,True)
 x=json.loads(buf.getvalue());assert x==json.load(open(base/'4051/out/witness-full.json'))
 buf=io.StringIO()
 with contextlib.redirect_stdout(buf):sn.main(b)
 y=json.loads(buf.getvalue());assert y==json.load(open(base/'4065/out/result.json'))
 sources=[(a/f['file'],f['sha'],4)for f in x['files']]+[(b/f['file'],f['sha'],f['codec'])for f in y['files']];columns={};rawBlobs=[];opaque=[];recipeBlobs=[];result=[]
 for path,sha,codec in sources:
  raw=path.read_bytes();assert j.m.sha(raw)==sha;rawBlobs.append(raw);info=j.inspect(path);assert info['compression']==codec;ranges=[];current=collections.defaultdict(bytearray)
  for st in info['stripes']:
   for k,col,off,n,*_ in st['streams']:
    if k!=1 or col==0 or n==0:continue
    if codec==4:plain,blocks=lz.parse_blocks(raw[off:off+n],info['compressionBlock'])
    else:plain,blocks=sn.blocks(raw[off:off+n],codec,info['compressionBlock'])
    start=len(current[col]);current[col].extend(plain);desc=(lz.encode_stream if codec==4 else sn.encode)(col,start,blocks);ranges.append((off,n,desc))
  for c,v in current.items():
   if c in columns:assert columns[c]==v
   else:columns[c]=bytes(v)
  restored=bytearray();p=0;manifest=bytearray(bytes([codec])+lz.varint(len(ranges)))
  for off,n,desc in sorted(ranges):
   assert off>=p;gap=raw[p:off];opaque.append(gap);recipeBlobs.append(desc);manifest.extend(lz.varint(len(gap))+lz.varint(len(desc)));restored.extend(gap);q=(lz.decode_stream if codec==4 else sn.stream)(desc,columns);assert q==raw[off:off+n];restored.extend(q);p=off+n
  gap=raw[p:];opaque.append(gap);manifest.extend(lz.varint(len(gap)));recipeBlobs.append(bytes(manifest));restored.extend(gap);assert bytes(restored)==raw
  result.append({'file':path.name,'producerGroup':path.parent.name,'codec':codec,'bytes':len(raw),'sha':sha})
 arms=[]
 for size in (4096,16384,65536):
  r,rn=lz.chunk_cost(rawBlobs,size);g,gn=lz.chunk_cost(opaque,size);q,qn=lz.chunk_cost(recipeBlobs,size);c,cn=lz.chunk_cost(columns.values(),size);arms.append({'chunkBytes':size,'rawFixedPayload':r,'rawChunks':rn,'normalizedFixedPayload':g+q+c,'normalizedChunks':gn+qn+cn,'opaque':g,'recipe':q,'shared':c})
 print(json.dumps({'files':result,'rawTotal':sum(map(len,rawBlobs)),'sharedColumns':len(columns),'sharedBytes':sum(map(len,columns.values())),'normalizedNoOpaqueDedup':sum(map(len,columns.values()))+sum(map(len,opaque))+sum(map(len,recipeBlobs)),'arms':arms},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1],sys.argv[2])
