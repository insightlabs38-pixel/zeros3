import pathlib,sys,json,hashlib,gzip
rows=[];target=pathlib.Path(__file__).with_name('fixtures')
for label,meta,root in zip(('wide','narrow'),('initial-source.json','source.json'),sys.argv[1:]):
 a=json.load(open('studies/4721/out/'+meta));p=pathlib.Path(root)/a['file'];z=p.read_bytes();assert hashlib.sha256(z).hexdigest()==a['sourceSHA'];g=gzip.compress(z,mtime=0,compresslevel=4);name=label+'.duckdb.gz';(target/name).write_bytes(g);rows.append(dict(label=label,source=meta,sourceSHA=a['sourceSHA'],sourceBytes=len(z),gzip=name,gzipSHA=hashlib.sha256(g).hexdigest(),gzipBytes=len(g)))
print(json.dumps(rows,separators=(',',':')))
