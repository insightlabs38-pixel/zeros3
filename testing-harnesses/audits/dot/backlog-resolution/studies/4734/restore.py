import pathlib,sys,json,hashlib,gzip
p=pathlib.Path(sys.argv[1]);p.mkdir(exist_ok=True);root=pathlib.Path(__file__).with_name('fixtures')
for label,meta,name in [('initial','initial-source.json','rle-initial.duckdb.gz'),('extended','source.json','rle.duckdb.gz')]:
 m=json.load(open('studies/4734/out/'+meta));g=(root/name).read_bytes();assert hashlib.sha256(g).hexdigest()==m['gzipSHA'];b=gzip.decompress(g);assert hashlib.sha256(b).hexdigest()==m['sourceSHA'] and len(b)==m['sourceBytes'];(p/(label+'.duckdb')).write_bytes(b)
