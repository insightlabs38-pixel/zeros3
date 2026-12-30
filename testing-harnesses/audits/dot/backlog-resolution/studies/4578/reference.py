"""Independent historical APFS tree promotion semantics, retaining attribute bytes."""
import contextlib,io,runpy,sys,json,hashlib,stat,pathlib
src=sys.argv[1];sha=lambda z:hashlib.sha256(z).hexdigest();rows=[]
for xid in (2,3,4):
 sys.argv=['studies/4564/reference.py',src,str(xid)]
 with contextlib.redirect_stdout(io.StringIO()):ns=runpy.run_path('studies/4564/reference.py')
 q=json.load(open(f'studies/4564/out/xid{xid}.json'));assert sha(ns['b'])==q['fileSHA'];out=[]
 for r in ns['rows']:
  v=dict(path=r['path'],mode=r['mode'],inode=r['inode'],size=r['size'],sha=r.get('sha',''),xattrs=r['xattrs'])
  if stat.S_ISLNK(r['mode']):
   attrs=[]
   for k,z in ns['items']:
    h=int.from_bytes(k[:8],'little')
    if h>>60==4 and h&((1<<60)-1)==r['inode'] and k[10:-1]==b'com.apple.fs.symlink':
     assert int.from_bytes(z[:2],'little')&2;attrs.append(z[4:])
   assert len(attrs)==1;raw=attrs[0];assert sha(raw)==next(a['sha'] for a in r['xattrs'] if a['name']=='com.apple.fs.symlink')
   target=raw[:-1] if raw.endswith(b'\0') else raw;assert target and b'\0' not in target
   v.update(targetSHA=sha(target),targetBytes=len(target),terminalNUL=len(raw)!=len(target))
  out.append(v)
 rows.append(dict(xid=xid,sourceSHA=q['fileSHA'],rows=out))
print(json.dumps(dict(rows=rows),separators=(',',':')))
