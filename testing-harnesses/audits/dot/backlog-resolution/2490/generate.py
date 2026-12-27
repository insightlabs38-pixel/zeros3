import pathlib,hashlib,json,subprocess
d=pathlib.Path(__file__).parent; w=d.parent.parent
source=pathlib.Path('/tmp/zs-base235/zeros3.go')
oci=w/'oci-fixtures/0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff.tar'
hdf=w/'studies/2129/fine.h5'
raw=source.read_bytes()
# Controlled long match source derived from genuine owner bytes.
repeat=d/'data/repeat.raw';repeat.write_bytes(raw[1<<20:(1<<20)+(32<<10)]*128)
rows=[]
for name,src,n,block,bid,level,mode in [
 ('full-hc9',source,len(raw),1<<20,6,9,'contiguous'),
 ('go-ext9',source,4<<20,256<<10,5,9,'external'),
 ('oci-ext10',oci,4<<20,64<<10,4,10,'external'),
 ('hdf-ext12',hdf,4<<20,64<<10,4,12,'external'),
 ('repeat-hc9',repeat,4<<20,1<<20,6,9,'contiguous')]:
 out=d/'data'/f'{name}.lz4'
 if mode=='external':
  subprocess.run([str(d/'generate-ext'),str(src),str(out),str(n),str(block),str(bid),str(level)],check=True)
 else:
  subprocess.run([str(w/'studies/2166/gen'),str(src),str(out),str(n),'0','1',str(level),str(bid)],check=True)
 p=src.read_bytes()[:n];b=out.read_bytes()
 rows.append(dict(name=name,n=n,block=block,level=level,mode=mode,source_sha256=hashlib.sha256(p).hexdigest(),frame_sha256=hashlib.sha256(b).hexdigest(),frame_bytes=len(b)))
repeat.unlink()
(d/'data/manifest.json').write_text(json.dumps(rows,indent=2)+'\n')
