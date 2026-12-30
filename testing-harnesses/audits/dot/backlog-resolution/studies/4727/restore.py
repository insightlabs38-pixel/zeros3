import pathlib,sys,json,gzip,hashlib
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);target=pathlib.Path(__file__).with_name('fixtures')
for x in json.load(open('studies/4727/out/source.json'))['rows']:
 g=(target/x['gzip']).read_bytes();assert hashlib.sha256(g).hexdigest()==x['gzipSHA'];b=gzip.decompress(g);assert len(b)==x['sourceBytes'] and hashlib.sha256(b).hexdigest()==x['sourceSHA'];(root/x['file']).write_bytes(b)
