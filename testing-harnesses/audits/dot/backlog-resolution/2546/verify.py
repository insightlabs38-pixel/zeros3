import pathlib,json,hashlib,blosc2,numpy as np
p=pathlib.Path(__file__).parent;d=pathlib.Path('/workspace/scratch/59970b1bf780/zs-sframe2539/native-hints')
f=json.loads((p.parent/'2539/fixtures.json').read_text());sha=lambda b:hashlib.sha256(b).hexdigest();n=0
for r in f['rows']:
 path=d/f"{r['name']}-{r['mode']}"/str(r['stage'])
 if r['mode']=='contig':path=path/'frame'
 a=blosc2.open(str(path),mode='r');assert tuple(a.shape)==tuple(r['shape']) and sha(np.ascontiguousarray(a[...]).tobytes())==r['logical'];n+=1
for r in f['sequence']:
 a=blosc2.open(str(d/'sequence'/str(r['stage'])),mode='r');assert a.nchunks==len(r['logical'])
 for i,h in enumerate(r['logical']):assert sha(a.decompress_chunk(i))==h;n+=1
print('external exact native-recovered SFrame/CFrame arrays and reordered logical chunks',n)
