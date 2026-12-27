import pathlib,shutil,json,hashlib,numpy as np,zarr
p=pathlib.Path(__file__).parent;src=p.parent/'2105'/'v3';out=p/'external-update'
if out.exists():shutil.rmtree(out)
shutil.copytree(src,out)
fix=json.loads((p.parent/'2105'/'fixture.json').read_text())
g=zarr.open_group(str(out),mode='a',zarr_format=3);rows={}
def sha(b):return hashlib.sha256(b).hexdigest()
for name,r in fix['arrays'].items():
 a=g[name];a[1:4,2:6,3:9]=17
 assert sha(np.ascontiguousarray(a[...]).tobytes())==r['updated_sha256']
 old={str(x.relative_to(src/name)):x.read_bytes() for x in (src/name).rglob('*') if x.is_file()}
 now={str(x.relative_to(out/name)):x.read_bytes() for x in (out/name).rglob('*') if x.is_file()}
 assert old['zarr.json']==now['zarr.json']
 changed=[x for x in set(old)|set(now) if old.get(x)!=now.get(x)]
 rows[name]={'old_bytes':sum(map(len,old.values())),'new_bytes':sum(map(len,now.values())),'changed_paths':sorted(changed),'changed_bytes':sum(len(now[x]) for x in changed if x in now),'changed_count':len(changed),'external_sha':r['updated_sha256']}
 print(name,'external changed',len(changed),'new encoded changed bytes',rows[name]['changed_bytes'])
(p/'external-results.json').write_text(json.dumps(rows,indent=2)+'\n')
