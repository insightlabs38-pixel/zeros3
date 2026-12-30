"""External LevelDB visible value-digest law over original replay copies."""
import pathlib,sys,json,hashlib,struct,plyvel
rows=[]
for study,root in zip(('4703','4707'),sys.argv[1:]):
 for r in json.load(open(f'studies/{study}/out/source.json'))['rows']:
  p=pathlib.Path(root)/r['profile'];db=plyvel.DB(str(p),create_if_missing=False);h=hashlib.sha256();n=logical=0
  for k,v in db:
   h.update(struct.pack('<QQ',len(k),len(v)));h.update(k);h.update(hashlib.sha256(v).digest());n+=1;logical+=len(k)+len(v)
  db.close();assert n==r['count'] and logical==r['logicalBytes'];rows.append(dict(study=study,profile=r['profile'],visibleRows=n,logicalBytes=logical,semanticSHA=h.hexdigest()))
print(json.dumps(dict(rows=rows),separators=(',',':')))
