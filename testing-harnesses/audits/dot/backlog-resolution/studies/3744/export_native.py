from index import *
import shutil
source=json.loads(pathlib.Path(sys.argv[1]).read_text())['documents']
hold=json.loads(pathlib.Path(sys.argv[2]).read_text())['documents']
base=pathlib.Path(sys.argv[3]);out=base/'zs-puffer3744-fixture';out.mkdir(exist_ok=True)
dsets={}
for d in source:dsets.setdefault(d['release'],[]).append(d)
# Fixed actual holdout paths never supplied to the index, plus a distributed
# sample of the actual source documents for membership/withdrawal comparisons.
probes=hold+sorted(source,key=lambda d:sha(identity(d).encode()))[:256]
results=[]
with tempfile.TemporaryDirectory(prefix='puffer-native-',dir=base) as tmp:
 idx=Index(pathlib.Path(tmp),4);bytag={}
 for i,(tag,ds) in enumerate(sorted(dsets.items())):
    inside=internal(ds);idx.screen(inside);bytag[tag]=keys(inside);idx.commit(tag,bytag[tag],protected=(i==0))
 idx.verify(bytag)
 victim=next(s for s in idx.segments if len(s['tags'])>1)['tags'][0]
 protected=sorted(dsets)[0]
 after1={k:v for k,v in bytag.items() if k!=victim}
 after2={k:v for k,v in after1.items() if k!=protected}
 allprobes=hold+source
 changes=oracle_screen(allprobes,bytag)^oracle_screen(allprobes,after1)
 changes |= oracle_screen(allprobes,after1)^oracle_screen(allprobes,after2)
 selected={identity(d):d for d in probes}
 selected.update((identity(d),d) for d in allprobes if identity(d) in changes)
 probes=list(selected.values())
 assert changes and changes<=set(selected)
 print("actual withdrawal transitions",len(changes),file=sys.stderr)
 def export(name):
    local=out/name
    if local.exists():shutil.rmtree(local)
    shutil.copytree(idx.root,local)
    expected=idx.screen(probes);assert expected==oracle_screen(probes,bytag)
    rows=[]
    for p in sorted(local.iterdir()):
        if p.is_file():rows.append(dict(path=p.name,size=p.stat().st_size,sha=sha(p.read_bytes())))
    results.append(dict(stage=name,files=rows,queries=[dict(id=identity(d),keys=d['keys'],hit=identity(d) in expected) for d in probes],hits=len(expected),tags=sorted(bytag)))
    print(name,len(rows),len(expected),file=sys.stderr)
 export('before')
 victim=next(s for s in idx.segments if len(s['tags'])>1)['tags'][0]
 idx.withdraw(victim);del bytag[victim];idx.verify(bytag);export('after-mixed-withdrawal')
 tag=sorted(dsets)[0];idx.withdraw(tag);del bytag[tag];idx.verify(bytag);export('after-protected-withdrawal')
print(json.dumps(results,sort_keys=True,separators=(',',':')))
