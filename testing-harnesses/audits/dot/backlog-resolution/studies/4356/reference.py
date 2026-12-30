"""Real field waveform three-representation exact carrier economics."""
import pathlib,sys,json,hashlib,importlib.util
root=pathlib.Path(__file__).parents[1];spec=importlib.util.spec_from_file_location('carrier',root/'4345/reference.py');m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
sha=lambda b:hashlib.sha256(b).hexdigest()
base2=pathlib.Path(sys.argv[1]);base3=pathlib.Path(sys.argv[2]);p2=json.loads(pathlib.Path(sys.argv[3]).read_text());p3=json.loads(pathlib.Path(sys.argv[4]).read_text())
files=[]
for p,v,base in [(p2,2,base2),(p3,3,base3)]:
 for r in p['rows']:
    src=(base/r['file']).read_bytes();assert sha(src)==r['sourceSHA'];files.append(dict(name=r['file'],src=src,layouts=[m.layout(q,v) for q in r['records']]))
assert len(files)==3
streams_and_pieces=[m.raw_streams(f['src'],f['layouts']) for f in files]
common={k:v for k,v in streams_and_pieces[0][0].items() if all(d.get(k)==v for d,p in streams_and_pieces[1:])}
assert len(common)==1 and len(next(iter(common.values())))==1152000
descs=[m.describe_file(f,p,common) for f,(d,p) in zip(files,streams_and_pieces)]
ordinary=m.pack(dict(mode='ordinary',files=[dict(name=f['name'],sha=sha(f['src']),body=m.b64(f['src'])) for f in files]))
raw=m.pack(dict(mode='raw',streams={k:m.b64(v) for k,v in common.items()},files=descs))
candidates={'ordinary':ordinary,'raw':raw}
for i,f in enumerate(files):
    candidates['keep-'+f['name']]=m.pack(dict(mode='multi-carrier',carrier=dict(name=f['name'],sha=sha(f['src']),body=m.b64(f['src']),layouts=f['layouts']),others=[d for j,d in enumerate(descs) if i!=j]))
def restore(b,mode):
    if mode in ('ordinary','raw'):return m.restore(b)
    import zlib
    x=json.loads(zlib.decompress(b));c=x['carrier'];p=m.unb(c['body']);assert sha(p)==c['sha'];streams,_=m.raw_streams(p,c['layouts'])
    out={c['name']:p}
    for d in x['others']:out[d['name']]=m.restore_file(d,streams)
    return out
expect={f['name']:f['src'] for f in files}
for k,b in candidates.items():assert restore(b,k)==expect,k
print(json.dumps(dict(sourceBytes=sum(len(f['src']) for f in files),commonRawBytes=sum(map(len,common.values())),records=sum(len(f['layouts']) for f in files),sizes={k:len(b) for k,b in candidates.items()},serializedSHA={k:sha(b) for k,b in candidates.items()},chosen=min(candidates,key=lambda k:len(candidates[k]))),separators=(',',':')))
