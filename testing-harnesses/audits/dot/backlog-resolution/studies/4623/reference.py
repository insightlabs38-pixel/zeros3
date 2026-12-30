"""Independent original direct inode modification timestamp and restoration identity."""
import pathlib,sys,json,hashlib,struct
root1,root2=map(pathlib.Path,sys.argv[1:3]);sha=lambda z:hashlib.sha256(z).hexdigest();rows=[]
for root,study in ((root1,4616),(root2,4621)):
 for q in json.load(open(f'studies/{study}/out/result.json'))['rows']:
  p=root/q['file'];b=p.read_bytes();assert sha(b)==q['fileSHA'];v=q['version'];isz=128 if v==1 else 256;entries=[]
  for x in q['rows']:
   raw=b[x['offset']:x['offset']+isz];assert sha(raw)==x['recordSHA']
   sec=struct.unpack_from('<I' if v==1 else '<q',raw,24 if v==1 else 40)[0];ns=struct.unpack_from('<i',raw,28 if v==1 else 64)[0];assert 0<=ns<10**9
   if study==4621:assert sec==1700000000 and ns==0
   entries.append(dict(path=x['path'],inode=x['inode'],mode=x['mode'],uid=x['uid'],gid=x['gid'],size=x['size'],mtimeSec=sec,mtimeNsec=ns,sha=x.get('sha',''),targetSHA=x.get('targetSHA',''),targetBytes=x.get('targetBytes',0)))
  rows.append(dict(study=study,file=q['file'],sourceSHA=q['fileSHA'],version=v,base=q['base'],entries=entries))
print(json.dumps(dict(rows=rows),separators=(',',':')))
