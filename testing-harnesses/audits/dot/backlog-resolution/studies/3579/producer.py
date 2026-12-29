import pathlib,sys,json,subprocess,hashlib
base=pathlib.Path(sys.argv[1]);d=base/'zs-nar3543';a=json.load(open(pathlib.Path(__file__).parent.parent/'3555/out/result.json'));out=d/'diamond-raw3579';out.mkdir(exist_ok=True)
rows=[]
for i,x in enumerate(a['objects']):
 src=d/'diamond-cache-a'/x['fields']['URL']
 assert hashlib.sha256(src.read_bytes()).hexdigest()==x['wire_sha']
 raw=subprocess.check_output(['zstd','-dc',str(src)]);assert len(raw)==x['nar_bytes'] and hashlib.sha256(raw).hexdigest()==x['nar_sha']
 p=out/f'{i}.nar';p.write_bytes(raw);rows.append(dict(store=x['store'],refs=x['refs'],raw=str(p),size=len(raw),sha=x['nar_sha']))
print(json.dumps(dict(root=a['root'],objects=rows),indent=2))
