import pathlib,sys,json,gzip,hashlib
base=pathlib.Path(sys.argv[1]);root=pathlib.Path(__file__).with_name('fixtures');rows=[]
for q in json.load(open('studies/4689/out/archives.json')):
 z=(root/(q['profile']+'.mdb.gz')).read_bytes();assert hashlib.sha256(z).hexdigest()==q['gzipSHA'];raw=gzip.decompress(z);assert len(raw)==q['sourceBytes'] and hashlib.sha256(raw).hexdigest()==q['sourceSHA'];p=base/q['path'];p.parent.mkdir(parents=True,exist_ok=True);p.write_bytes(raw);rows.append(dict(profile=q['profile'],sourceSHA=q['sourceSHA'],sourceBytes=q['sourceBytes']))
print(json.dumps(rows,separators=(',',':')))
