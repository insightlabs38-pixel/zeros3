import pathlib,sys,json,hashlib
base=pathlib.Path(sys.argv[1]);d=base/'zs-nar3543';x=json.load(open(pathlib.Path(__file__).parent.parent/'3580/out/producers.json'));expected={o['store']:o for o in x['objects']};rows=[]
for codec in ('none','zstd'):
 cache=d/f'listing3587-{codec}';r=[]
 for p in sorted(cache.glob('*.narinfo')):
  raw=p.read_text();fields=dict(line.split(': ',1)for line in raw.splitlines());o=expected[fields['StorePath']];wire=(cache/fields['URL']).read_bytes()
  assert len(wire)==int(fields['FileSize']) and o['size']==int(fields['NarSize']) and sorted(pathlib.Path(a).name for a in o['refs'])==fields['References'].split()
  r.append(dict(store=o['store'],refs=o['refs'],raw=raw,wire=len(wire),nar=o['size'],wire_sha=hashlib.sha256(wire).hexdigest(),nar_sha=o['sha']))
 assert len(r)==42;rows.append(dict(codec=codec,objects=r,root=x['root'],edges=x['edges'],wire=sum(o['wire']for o in r),nar=sum(o['nar']for o in r)))
print(json.dumps(rows,indent=2))
