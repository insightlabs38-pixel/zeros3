from pathlib import Path
import hashlib,json,gzip,shutil
d=Path(__file__).parent
layout=d/'layout'
blob=layout/'blobs/sha256'
blob.mkdir(parents=True,exist_ok=True)
def enc(x):return json.dumps(x,sort_keys=True,separators=(',',':')).encode()
def sha(b):return hashlib.sha256(b).hexdigest()
def put(b,kind):
 h=sha(b);p=blob/h
 if not p.exists():p.write_bytes(b)
 return {'digest':'sha256:'+h,'size':len(b),'mediaType':kind}
base=Path('/tmp/zs-resume/oci-fixtures/0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff')
raws=[base.with_suffix('.tar').read_bytes(),Path('/tmp/zs-resume/studies/2227/overlay1.tar').read_bytes(),Path('/tmp/zs-resume/studies/2227/overlay2.tar').read_bytes()]
wires=[base.with_suffix('.zst').read_bytes(),gzip.compress(raws[1],mtime=0),raws[2]]
layers=[put(w,'application/vnd.oci.image.layer.v1.tar'+s) for w,s in zip(wires,['+zstd','+gzip',''])]
manifests=[];expected={}
for order,tag in [([0,1,2],'one'),([0,2,1],'two')]:
 diffs=['sha256:'+sha(raws[i]) for i in order]
 cfg=put(enc({'architecture':'amd64','os':'linux','rootfs':{'type':'layers','diff_ids':diffs},'config':{}}),'application/vnd.oci.image.config.v1+json')
 doc=put(enc({'schemaVersion':2,'mediaType':'application/vnd.oci.image.manifest.v1+json','config':cfg,'layers':[layers[i] for i in order]}),'application/vnd.oci.image.manifest.v1+json')
 manifest=dict(doc);manifest['annotations']={'org.opencontainers.image.ref.name':tag};manifests.append(manifest)
 chain=diffs[0]
 for x in diffs[1:]:chain='sha256:'+sha((chain+' '+x).encode())
 expected[doc['digest']]={'config':cfg['digest'],'layers':[layers[i]['digest'] for i in order],'diffs':diffs,'chain':chain}
(layout/'oci-layout').write_bytes(enc({'imageLayoutVersion':'1.0.0'}))
(layout/'index.json').write_bytes(enc({'schemaVersion':2,'mediaType':'application/vnd.oci.image.index.v1+json','manifests':manifests}))
(d/'fixture.json').write_text(json.dumps(expected,indent=1)+'\n')
print('actual layout bytes',sum(p.stat().st_size for p in layout.rglob('*') if p.is_file()),'manifests',json.dumps(expected))
