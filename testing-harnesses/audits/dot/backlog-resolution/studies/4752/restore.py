import pathlib,sys,json,gzip,hashlib
root=pathlib.Path(sys.argv[1]);root.mkdir(parents=True,exist_ok=True);n=int(sys.argv[2]);cwd=pathlib.Path(f'studies/{n}');
for a in json.load(open(cwd/'out/source.json')):
 g=(cwd/'fixtures'/(a['file']+'.gz')).read_bytes();assert hashlib.sha256(g).hexdigest()==a['gzipSHA'];z=gzip.decompress(g);assert len(z)==a['sourceBytes'] and hashlib.sha256(z).hexdigest()==a['sourceSHA'];(root/a['file']).write_bytes(z)
