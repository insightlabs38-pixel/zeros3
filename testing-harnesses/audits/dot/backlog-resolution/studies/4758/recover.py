import pathlib,sys,duckdb,json,hashlib,gzip
root=pathlib.Path(sys.argv[1]);out=[];sha=lambda b:hashlib.sha256(b).hexdigest()
for ver in ('v1.5.0','v2.0.0'):
 p=root/(ver+'.duckdb');z=p.read_bytes();g=(pathlib.Path(__file__).with_name('fixtures')/(p.name+'.gz')).read_bytes();assert gzip.decompress(g)==z;c=duckdb.connect(str(p),read_only=True);q=c.execute("PRAGMA storage_info('t')");rows=[dict(zip([x[0] for x in q.description],v)) for v in q.fetchall()];c.close();out.append(dict(profile=ver,file=p.name,sourceSHA=sha(z),sourceBytes=len(z),gzipSHA=sha(g),gzipBytes=len(g),storage=rows))
print(json.dumps(out,separators=(',',':'),default=str))
