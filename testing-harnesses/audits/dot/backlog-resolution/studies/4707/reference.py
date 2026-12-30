import pathlib,sys,json,hashlib,struct,plyvel
root=pathlib.Path(sys.argv[1]);src=json.load(open('studies/4707/out/source.json'));rows=[]
for r in src['rows']:
 p=root/r['profile']
 for f in r['files']:assert hashlib.sha256((p/f['name']).read_bytes()).hexdigest()==f['sha']
 db=plyvel.DB(str(p),create_if_missing=False);h=hashlib.sha256();n=logical=0
 for k,v in db:h.update(struct.pack('<QQ',len(k),len(v)));h.update(k);h.update(v);n+=1;logical+=len(k)+len(v)
 db.close();assert n==r['count'] and logical==r['logicalBytes'] and h.hexdigest()==r['logicalSHA'];rows.append(dict(profile=r['profile'],count=n,logicalBytes=logical,logicalSHA=h.hexdigest()))
print(json.dumps(dict(rows=rows),separators=(',',':')))
