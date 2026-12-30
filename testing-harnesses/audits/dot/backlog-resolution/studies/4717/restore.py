import pathlib,sys,json,hashlib,gzip
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);target=pathlib.Path(__file__).with_name('fixtures')
for x in json.load(open('studies/4717/out/archive.json')):
 parts=[]
 for p in x['parts']:
  b=(target/p['name']).read_bytes();assert len(b)==p['bytes'] and hashlib.sha256(b).hexdigest()==p['sha'];parts.append(b)
 g=b''.join(parts);assert hashlib.sha256(g).hexdigest()==x['gzipSHA'];b=gzip.decompress(g);assert len(b)==x['sourceBytes'] and hashlib.sha256(b).hexdigest()==x['sourceSHA'];(root/x['file']).write_bytes(b)
