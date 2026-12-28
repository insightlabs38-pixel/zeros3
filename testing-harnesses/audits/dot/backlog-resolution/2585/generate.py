import pathlib,json,hashlib,shutil,numpy as np,tensorstore as ts,subprocess
p=pathlib.Path(__file__).parent;d=pathlib.Path('/workspace/scratch/59970b1bf780/zs-java-n5-2585');d.mkdir(exist_ok=True)
sha=lambda b:hashlib.sha256(b).hexdigest()
rows=json.loads((p.parent/'2562/datasets.json').read_text());raws=[x for x in json.loads((p.parent/'2557/fixtures.json').read_text()) if x['name']=='raw']
# Additional actual Java 64-byte legacy blocks wrapping a real complete N5 dataset.
src=pathlib.Path(raws[0]['path']);dest=d/'java-64-source';dest.mkdir(exist_ok=True)
meta=json.loads((src/'attributes.json').read_text());meta['compression']=dict(type='lz4',blockSize=64);(dest/'attributes.json').write_text(json.dumps(meta)+'\n')
jobs=[]
for key in raws[0]['files']:
 if key!='attributes.json':jobs.append(f'{src/key}\t{dest/key}\t16\t64')
(p/'java64.tsv').write_text('\n'.join(jobs)+'\n')
jar='/workspace/scratch/59970b1bf780/zs-java-n5-2562/lz4-java-1.8.0.jar'
result=subprocess.run(['java','-cp',jar,str(p.parent/'2562/Produce.java'),str(p/'java64.tsv')],check=True,capture_output=True,text=True);print(result.stdout.strip())
files={}
for f in sorted(dest.rglob('*')):
 if f.is_file():
  b=f.read_bytes();files[f.relative_to(dest).as_posix()]=dict(sha=sha(b),bytes=len(b))
rows.append(dict(name='java-lz4-64',stage=0,path=str(dest),shape=raws[0]['shape'],dtype=raws[0]['dtype'],files=files,queries=raws[0]['queries']))
out=[]
for f in rows:
 name=f['name']+'-'+str(f['stage']);ref=raws[f['stage']];src=pathlib.Path(ref['path']);work=d/(name+'-raw-oracle');shutil.copytree(src,work,dirs_exist_ok=True)
 spec=dict(driver='n5',kvstore=dict(driver='file',path=str(work)+'/'));a=ts.open(spec).result();original=a.read().result();assert sha(np.ascontiguousarray(original).tobytes())==f['queries'][0]['sha']
 edits=[]
 for i,sel in enumerate([(slice(15,23,2),slice(8,15,2),slice(11,19,2)),(slice(63,65),slice(23,25),slice(51,53))]):
  values=np.ascontiguousarray(np.bitwise_xor(original[sel],np.int16(3)))
  raw=d/f'{name}-{i}.bin';raw.write_bytes(values.tobytes());a[sel].write(values).result();original[sel]=values;actual=ts.open(spec).result().read().result();assert np.array_equal(actual,original)
  edits.append(dict(region=','.join(f'{s.start}:{s.stop}:{s.step or 1}'for s in sel),path=str(raw),sha=sha(raw.read_bytes()),logicalSHA=sha(np.ascontiguousarray(actual).tobytes()),shape=list(values.shape)))
 out.append(dict(name=name,path=f['path'],files=f['files'],shape=f['shape'],dtype=f['dtype'],originalSHA=f['queries'][0]['sha'],edits=edits))
 print(name,'actual raw TensorStore edit oracle',len(edits),'original Java files',len(f['files']))
(p/'fixtures.json').write_text(json.dumps(out,indent=1)+'\n')
