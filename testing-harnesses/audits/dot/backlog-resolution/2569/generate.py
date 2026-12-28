import pathlib,json,hashlib,shutil,numpy as np,tensorstore as ts
p=pathlib.Path(__file__).parent;d=pathlib.Path('/workspace/scratch/59970b1bf780/zs-n5-2569');d.mkdir(exist_ok=True)
sha=lambda x:hashlib.sha256(x).hexdigest()
src=json.loads((p.parent/'2557/fixtures.json').read_text())+json.loads((p.parent/'2559/fixtures.json').read_text())
res=[]
for f in src:
 if f['stage']!=0 or f['name'] not in ['raw','gzip','zlib','zstd','raw-trimmed','gzip-trimmed','sparse-zstd']:continue
 name=f['name'];path=d/(name+'-external');shutil.copytree(f['path'],path,dirs_exist_ok=True)
 spec=dict(driver='n5',kvstore=dict(driver='file',path=str(path)+'/'));a=ts.open(spec).result();orig=a.read().result();assert sha(np.ascontiguousarray(orig).tobytes())==f['logicalSHA']
 # Cross regular boundaries in all three dimensions, then clear a whole visible cell.
 sel=(slice(15,22),slice(8,13),slice(11,17));data=np.ascontiguousarray(np.flip(orig[sel])+np.int16(29),dtype='<i2')
 raw=d/(name+'-edit.bin');raw.write_bytes(data.tobytes());a[sel].write(data).result();want=orig.copy();want[sel]=data
 reopen=ts.open(spec).result();assert np.array_equal(reopen.read().result(),want)
 edits=[dict(region='15:22,8:13,11:17',path=str(raw),sha=sha(raw.read_bytes()),logicalSHA=sha(np.ascontiguousarray(want).tobytes()))]
 zero=(slice(0,17),slice(0,10),slice(0,13));data=np.zeros((17,10,13),dtype='<i2');raw=d/(name+'-zero.bin');raw.write_bytes(data.tobytes());a[zero].write(data).result();want[zero]=0;assert np.array_equal(ts.open(spec).result().read().result(),want)
 edits.append(dict(region='0:17,0:10,0:13',path=str(raw),sha=sha(raw.read_bytes()),logicalSHA=sha(np.ascontiguousarray(want).tobytes())))
 res.append(dict(name=name,path=f['path'],files=f['files'],shape=f['shape'],dtype=f['dtype'],originalSHA=f['logicalSHA'],edits=edits))
 print(name,'two actual producer edits',edits[0]['logicalSHA'],edits[1]['logicalSHA'])
(p/'fixtures.json').write_text(json.dumps(res,indent=1)+'\n')
