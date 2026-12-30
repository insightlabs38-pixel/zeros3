import pathlib,gzip,json,hashlib,sys
root=pathlib.Path(sys.argv[1]);root.mkdir(parents=True,exist_ok=True)
for n,f in [(4724,'strings.duckdb'),(4734,'rle.duckdb')]:
 m=json.load(open(f'studies/{n}/out/source.json'));g=pathlib.Path(f'studies/{n}/fixtures/{f}.gz').read_bytes();assert hashlib.sha256(g).hexdigest()==m['gzipSHA'];b=gzip.decompress(g);assert hashlib.sha256(b).hexdigest()==m['sourceSHA'] and len(b)==m['sourceBytes'];(root/f).write_bytes(b)
