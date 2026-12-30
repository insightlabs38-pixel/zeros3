import hashlib,json,math,pathlib,sys,time
import laspy,numpy as np
from laspy.copc import CopcReader,load_octree_for_query
small,large=map(pathlib.Path,sys.argv[1:3]);fs=json.loads(pathlib.Path('studies/4218/out/result.json').read_text())+json.loads(pathlib.Path('studies/4219/out/result.json').read_text())
def sha(b):return hashlib.sha256(b).hexdigest()
def key(k):return k.level,k.x,k.y,k.z
def cube(f,k,q):
 d,x,y,z=k;side=math.ldexp(2*f['half'],-d)
 return all(f['center'][i]-f['half']+v*side<=q['max'][i] and f['center'][i]-f['half']+(v+1)*side>=q['min'][i] for i,v in enumerate((x,y,z)))
def multiset(a):
 if not len(a):return sha(b'')
 v=np.ascontiguousarray(a).view(np.dtype(('V',a.dtype.itemsize))).reshape(-1)
 return sha(np.sort(v).tobytes())
out=[]
for f in fs:
 p=(large if f['file'].startswith('autzen-') else small)/f['file'];assert sha(p.read_bytes())==f['sourceSHA']
 physical={tuple(e['key']):(e['offset'],e['size'],e['points']) for page in f['pages'] for e in page['entries'] if e['points']>=0}
 queries=[]
 with CopcReader.open(p) as r:
  nodes=load_octree_for_query(r.source,r.copc_info,r.root_page);assert {key(n.key):(n.offset,n.byte_size,n.point_count) for n in nodes}==physical
  for q in f['queries']:
   # Level selection is independent of bounding data; spatial-only controls.
   if q['mode']=='level':continue
   a=np.round((np.array(q['min'])-r.header.offsets)/r.header.scales).astype(np.int64);z=np.round((np.array(q['max'])-r.header.offsets)/r.header.scales).astype(np.int64)
   queries.append(dict(query=q,min=a,max=z,old=0,new=0,oldChunks=0,newChunks=0,rows=[]))
  summary=[];total=0;peak=0;start=time.time()
  for node in nodes:
   k=key(node.key);n=node.point_count
   if not n:continue
   # Bounded independent one-node decode, no whole 10M record array.
   points=r._fetch_and_decompress_points_of_nodes([node]);assert len(points)==n
   total+=n;peak=max(peak,points.array.nbytes)
   low=np.array([points.X.min(),points.Y.min(),points.Z.min()],dtype=np.int64);high=np.array([points.X.max(),points.Y.max(),points.Z.max()],dtype=np.int64)
   summary.append(dict(key=k,count=n,rawMin=low.tolist(),rawMax=high.tolist(),decodedSHA=sha(points.array.tobytes())))
   for q in queries:
    old=cube(f,k,q['query'])
    if not old:continue
    q['old']+=node.byte_size;q['oldChunks']+=1
    take=bool(np.all((low<=q['max'])&(high>=q['min'])))
    if take:
     q['new']+=node.byte_size;q['newChunks']+=1
    if 'outputPoints' in q['query']:
     mask=(q['min'][0]<=points.X)&(points.X<=q['max'][0])&(q['min'][1]<=points.Y)&(points.Y<=q['max'][1])&(q['min'][2]<=points.Z)&(points.Z<=q['max'][2])
     if not take:assert not np.any(mask)
     elif np.any(mask):q['rows'].append(points.array[mask].copy())
  assert total==f['points']
  result=[]
  for q in queries:
   original=q['query'];assert q['old']==original['compressedBytes'] and q['oldChunks']==original['selectedChunks']
   d=dict(mode=original['mode'],oldBytes=q['old'],newBytes=q['new'],oldChunks=q['oldChunks'],newChunks=q['newChunks'])
   if 'outputPoints' in original:
    a=np.concatenate(q['rows']) if q['rows'] else np.array([],dtype=points.array.dtype)
    assert len(a)==original['outputPoints'] and multiset(a)==original['pointMultisetSHA'];d.update(points=len(a),pointMultisetSHA=multiset(a))
   result.append(d)
  out.append(dict(file=f['file'],sourceSHA=f['sourceSHA'],points=total,nodeCount=len(summary),peakDecodedNodeBytes=peak,summaryRawXYZBytes=len(summary)*24,summary=summary,results=result))
print(json.dumps(out,separators=(',',':')))
