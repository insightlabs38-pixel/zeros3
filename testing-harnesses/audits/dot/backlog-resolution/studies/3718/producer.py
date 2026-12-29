"""Exact owned stdlib fixture, no site packages or external paths."""
import hashlib,json,pathlib,shutil,sys,sysconfig
base=pathlib.Path(sys.argv[1]);d=base/'zs-workset3718';target=d/'source';target.mkdir(parents=True,exist_ok=True)
root=pathlib.Path(sysconfig.get_path('stdlib')).resolve()
manifest=[]
for p in sorted(root.rglob('*')):
 rel=p.relative_to(root)
 if 'site-packages' in rel.parts or not p.is_file() or p.is_symlink():continue
 h=hashlib.sha256(p.read_bytes()).hexdigest();n=p.stat().st_size;manifest.append((str(rel),h,n));dst=target/rel
 dst.parent.mkdir(parents=True,exist_ok=True)
 if not dst.exists():shutil.copy2(p,dst)
 assert hashlib.sha256(dst.read_bytes()).hexdigest()==h
expected=json.load(open(pathlib.Path(__file__).parent.parent/'3716/out/result.json'))
assert hashlib.sha256(json.dumps(manifest,separators=(',',':')).encode()).hexdigest()==expected['manifest_sha']
assert len(manifest)==expected['image_files']
(d/'manifest.json').write_text(json.dumps([dict(path=p,sha=h,size=n)for p,h,n in manifest],separators=(',',':'))+'\n')
print(json.dumps(dict(files=len(manifest),manifest_sha=expected['manifest_sha'],logical=sum(n for _,_,n in manifest))))
