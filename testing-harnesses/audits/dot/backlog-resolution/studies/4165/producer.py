import json,hashlib,io,pathlib,sys
import cbor2
root=pathlib.Path(sys.argv[1]);assets=pathlib.Path(sys.argv[2]);out=pathlib.Path(sys.argv[3]);out.mkdir(parents=True,exist_ok=True)
def sha(b):return hashlib.sha256(b).hexdigest()
# Independent simple recursive wire boundary oracle, not a semantic decoder.
def parse(b):
 nodes=[]
 def item(p,parent=-1,depth=0):
  if depth>300 or p>=len(b):raise ValueError('extent')
  start=p;x=b[p];p+=1;major,ai=x>>5,x&31
  if ai<24:arg=ai
  elif ai<=27:n=1<<(ai-24);arg=int.from_bytes(b[p:p+n],'big');p+=n
  elif ai==31:arg=0
  else:raise ValueError('reserved')
  if p>len(b) or ai==31 and major not in (2,3,4,5):raise ValueError('head')
  if major==7 and ai==24 and arg<32:raise ValueError('simple')
  idx=len(nodes);nodes.append(dict(offset=start,head=p-start,major=major,additional=ai,argument=arg,indefinite=ai==31,parent=parent));children=0
  if major in (2,3):
   if ai!=31:
    if arg>len(b)-p:raise ValueError('string extent')
    if major==3:b[p:p+arg].decode('utf8')
    p+=arg
   else:
    while p<len(b) and b[p]!=255:
     if b[p]>>5!=major or b[p]&31==31:raise ValueError('indefinite chunk')
     p=item(p,idx,depth+1);children+=1
    if p>=len(b):raise ValueError('break')
    p+=1
  elif major in (4,5,6):
   if ai==31:
    while p<len(b) and b[p]!=255:p=item(p,idx,depth+1);children+=1
    if p>=len(b) or major==5 and children%2:raise ValueError('map/break')
    p+=1
   else:
    count=1 if major==6 else arg*(2 if major==5 else 1)
    if count>len(b)-p:raise ValueError('child extent')
    for _ in range(count):p=item(p,idx,depth+1);children+=1
  nodes[idx].update(size=p-start,children=children,subtreeEnd=len(nodes),sha=sha(b[start:p]))
  return p
 p=0;roots=[]
 while p<len(b):roots.append(len(nodes));p=item(p)
 return nodes,roots
parts=[];provenance=[];refused=[]
def add(name,b,kind):
 nodes,roots=parse(b)
 if len(roots)!=1:raise ValueError('source must contain one item')
 stream=io.BytesIO(b)
 try:
  cbor2.CBORDecoder(stream).decode()
  if stream.tell()!=len(b):raise ValueError('independent semantic boundary')
  independent='cbor2 full item boundary'
 except (cbor2.CBORDecodeError,ValueError,OverflowError,TypeError) as e:
  independent='semantic decoder refused: '+type(e).__name__
 parts.append(b);provenance.append(dict(name=name,kind=kind,sha=sha(b),bytes=len(b),independent=independent))
vectors=json.loads((root/'appendix_a.json').read_bytes())
for i,v in enumerate(vectors):
 raw=v.get('hex')
 if raw:
  if raw.lower()=='f818':
   refused.append({'name':'appendix-a-'+str(i),'sha':sha(bytes.fromhex(raw)),'reason':'RFC8949 §3.3 explicitly not well-formed; historical vector retained separately','wire':raw})
  else:add('appendix-a-'+str(i),bytes.fromhex(raw),'upstream CBOR RFC vector')
for p in sorted(root.glob('*--*.json')):
 d=json.loads(p.read_bytes());o=d.get('output',{});raw=o.get('cbor')
 if isinstance(raw,str):
  try:b=bytes.fromhex(raw)
  except ValueError:continue
  add(p.name,b,'public COSE/CWT structural test output only')
# Actual independent source metadata produced through cbor2 deterministic
# and ordinary serializers; not original CBOR producer files.
for p in sorted(assets.glob('*.gltf')):
 d=json.loads(p.read_bytes())
 for canonical in (False,True):
  b=cbor2.dumps(d,canonical=canonical)
  add(p.name+f'/canonical={canonical}',b,'independent CBOR serialization of actual Khronos asset metadata')
# Explicit structural controls, not actual producer files; no crypto meaning.
for i,h in enumerate(['1801','190001','bf616101616102ff','9f01820203ff','5f42010243030405ff','7f626162626364ff','d82a43000102','f97e01','fb8000000000000000','f820','9f5f40ffff']):
 add('control-'+str(i),bytes.fromhex(h),'specified raw structural control')
b=b''.join(parts);nodes,roots=parse(b);assert len(roots)==len(parts)
for i,r in enumerate(roots):assert nodes[r]['sha']==provenance[i]['sha']
(out/'sequence.cbor').write_bytes(b)
# Native test verifies all offsets/shape against this independent wire walk.
(out/'directory.json').write_text(json.dumps(nodes,separators=(',',':'))+'\n')
print(json.dumps(dict(source_sha=sha(b),source_bytes=len(b),roots=roots,items=len(nodes),directory_sha=sha((out/'directory.json').read_bytes()),provenance=provenance,refused=refused),indent=2,sort_keys=True))
