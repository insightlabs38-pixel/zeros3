import pathlib,sys,json,struct,hashlib
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);xs=json.load(open('studies/3188/out/result.json'))['sources'];rows=[]
for x in xs:
 b=(root/x['file']).read_bytes();assert hashlib.sha256(b).hexdigest()==x['sha']
 for g in x['groups']:
  for c in g['columns']:
   for j,p in enumerate(c['pages']):
    if p['mode']!='alp':continue
    raw=b[p['payload']:p['end']];ll=struct.unpack_from('<I',raw)[0];v=raw[4+ll:];name=f"{x['file']}-g{g['group']}-c{c['column']}-p{j}.alp";(out/name).write_bytes(v)
    rows.append(dict(file=name,width=p['width'],nonnull=p['nonnull'],wire_sha=hashlib.sha256(v).hexdigest(),decoded_sha=p['raw_sha']))
print(json.dumps(rows,indent=2))
