"""Independent exact F2FS logical-tree restoration plan from original physical image ranges."""
import pathlib,sys,json,hashlib
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();q=json.load(open('studies/4568/out/result.json'))['rows'];trees=json.load(open('studies/4570/out/result.json'))['rows'];rows=[]
for a,t in zip(q,trees):
 b=(root/a['file']).read_bytes();assert sha(b)==a['fileSHA']==t['fileSHA'];files={v['inode']:v for v in a['records']};seen={};ops=[];logical=physical=0
 for e in t['entries']:
  if e['directory']:ops.append(dict(op='mkdir',path=e['path'],mode=e['mode']));continue
  if e['symlink']:ops.append(dict(op='symlink',path=e['path'],targetSHA=e['targetSHA']));continue
  i=e['inode']
  if i in seen:ops.append(dict(op='link',path=seen[i],to=e['path'],inode=i));continue
  seen[i]=e['path'];p=files[i];data=b'';ranges=[]
  for x in p['runs']:
   assert len(data)==x['logical'];n=x['bytes'];off=x['offset']
   if off is None:data+=b'\0'*n;ranges.append(dict(zeros=n))
   else:data+=b[off:off+n];ranges.append(dict(offset=off,bytes=n));physical+=n
  assert len(data)==p['size'] and sha(data)==p['sha'];logical+=len(data);ops.append(dict(op='compose',path=e['path'],inode=i,mode=e['mode'],bytes=len(data),sha=p['sha'],ranges=ranges))
 rows.append(dict(feature=a['feature'],fileSHA=a['fileSHA'],logicalUniqueBytes=logical,sourceRangeBytes=physical,ops=ops))
print(json.dumps(dict(rows=rows,volumes=len(rows),ops=sum(len(x['ops']) for x in rows)),separators=(',',':')))
