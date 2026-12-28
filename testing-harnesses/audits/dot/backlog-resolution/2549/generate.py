import pathlib,json,hashlib,struct,msgpack,blosc2,numpy as np
p=pathlib.Path(__file__).parent;d=pathlib.Path('/workspace/scratch/59970b1bf780/zs-b2-meta2549');d.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
r=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();assert sha(r)=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
a=np.frombuffer(r[:65536],dtype=np.uint8).reshape(256,256)
path=d/'large-opaque.b2nd';x=blosc2.asarray(a,chunks=(64,64),blocks=(16,16),urlpath=str(path),mode='w',meta={'go_source':r[:2<<20],'version':{'revision':'DF235'}})
y=blosc2.open(str(path),mode='r');assert y.meta['go_source']==r[:2<<20] and np.array_equal(y[...],a)
files=[('large-opaque',path)]
for row in json.loads((p.parent/'2544/fixtures.json').read_text()):
 files.append((row['name'],pathlib.Path(row['path'])))
for row in json.loads((p.parent/'2543/fixtures.json').read_text()):
 if row['name'] in ('scalar','empty','rank8'):files.append((row['name'],pathlib.Path(row['path'])))
rows=[]
for name,path in files:
 b=path.read_bytes();h=struct.unpack_from('>I',b,11)[0];m=msgpack.unpackb(b[:h],raw=False,strict_map_key=False);off=m[-1][1]['b2nd'];assert b[off]==0xc6;n=struct.unpack_from('>I',b,off+1)[0];z=b[off+5:off+5+n]
 rows.append(dict(name=name,path=str(path),sha=sha(b),metadataSHA=sha(z),header=h))
(p/'fixtures.json').write_text(json.dumps(rows,indent=1)+'\n')
print('actual selected metadata fixtures',len(rows))
