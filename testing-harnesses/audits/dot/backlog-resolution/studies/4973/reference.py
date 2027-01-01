"""DF238 original tar member reuse idea: actual upstream source releases.
Compute exact body and semantic metadata identity, not inferred header equality.
No ZeroS3 native physical or decode-skip claim.
"""
import sys,pathlib,tarfile,hashlib,collections,json,time
def sha_file(p):
 h=hashlib.sha256()
 with p.open('rb') as f:
  for b in iter(lambda:f.read(1<<20),b''):h.update(b)
 return h.hexdigest()
def manifest(p):
 rows={};source=sha_file(p);t=time.perf_counter()
 with tarfile.open(p,'r|xz') as tar:
  for item in tar:
   parts=item.name.split('/',1)
   if len(parts)!=2 or not parts[1]:continue
   rel=parts[1];assert rel not in rows,rel
   meta=(item.type.hex(),item.mode,item.uid,item.gid,item.mtime,item.linkname,tuple(sorted((k,v) for k,v in item.pax_headers.items() if k.startswith('SCHILY.xattr.'))))
   if item.isfile():
    h=hashlib.sha256();n=0
    f=tar.extractfile(item)
    for b in iter(lambda:f.read(1<<20),b''):h.update(b);n+=len(b)
    assert n==item.size
    row=(n,h.hexdigest(),meta)
   else:row=(0,None,meta)
   rows[rel]=row
 return source,rows,time.perf_counter()-t
last=None
for p in sorted(pathlib.Path(sys.argv[1]).glob('*.tar.xz')):
 source,rows,elapsed=manifest(p);files={k:v for k,v in rows.items() if v[1] is not None}
 by=collections.defaultdict(list)
 if last:
  for k,v in last.items():
   if v[1] is not None:by[(v[0],v[1])].append(k)
 stats=collections.Counter();changed_meta=collections.Counter();new_keys=0
 for k,v in files.items():
  n,h,m=v;stats['files']+=1;stats['bytes']+=n
  matched=by.get((n,h),[])
  if matched:
   stats['any_files']+=1;stats['any_bytes']+=n
  if last and k in last:
   prior=last[k]
   if prior[:2]==v[:2]:
    stats['path_files']+=1;stats['path_bytes']+=n
    if prior[2]==v[2]:stats['same_meta_files']+=1;stats['same_meta_bytes']+=n
    else:
     for i,nm in enumerate(('type','mode','uid','gid','mtime','link','xattrs')):
      if prior[2][i]!=m[i]:changed_meta[nm]+=1
   elif prior[2]==v[2]:stats['same_header_but_changed_body']+=1;stats['same_header_but_changed_body_bytes']+=n
  new_keys+=len(json.dumps({'key':h,'path':k,'size':n},separators=(',',':')).encode())+1
 record=dict(file=p.name,source_sha256=source,archive_bytes=p.stat().st_size,entries=len(rows),scan_seconds=elapsed,exact_member_index_json_bytes=new_keys,changed_meta=dict(changed_meta),**stats)
 print(json.dumps(record,sort_keys=True),flush=True)
 last=rows
