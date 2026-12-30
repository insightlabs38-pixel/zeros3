import pathlib,sys,gzip,json,hashlib
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);rows=[]
for q in json.load(open('studies/4673/out/result.json'))['rows']:
 z=(pathlib.Path(__file__).with_name('fixtures')/(q['file']+'.gz')).read_bytes();assert hashlib.sha256(z).hexdigest()==q['gzipSHA'];raw=gzip.decompress(z);assert len(raw)==q['bytes'] and hashlib.sha256(raw).hexdigest()==q['sha'];(root/q['file']).write_bytes(raw);rows.append(dict(file=q['file'],bytes=len(raw),sha=q['sha']))
print(json.dumps(rows,separators=(',',':')))
