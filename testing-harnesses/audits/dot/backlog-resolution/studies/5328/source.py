import pathlib,json,hashlib,random,sys,os
root=pathlib.Path(os.environ.get('ZS_GO_ROOT','/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go'))/'src'
base=pathlib.Path(__file__).resolve().parents[1]
old={x['name'] for x in json.load(open(base/'5061/out/source.json'))}
paths=[p for p in root.rglob('*.go') if p.is_file() and str(p.relative_to(root)) not in old and 1024<=p.stat().st_size<=131072 and not p.name.endswith('_test.go')]
paths.sort();random.Random(5328).shuffle(paths)
rows=[];size=0
for p in paths:
 b=p.read_bytes()
 if size+len(b)>30*1024*1024:continue
 rows.append({'name':str(p.relative_to(root)),'bytes':len(b),'sha256':hashlib.sha256(b).hexdigest()});size+=len(b)
 if len(rows)>=1536:break
assert len(rows)>=1000
(base/'5328/out/source.json').write_text(json.dumps(rows,indent=2)+'\n');print(len(rows),size)
