from pathlib import Path
import urllib.request,json,hashlib,concurrent.futures
root=Path(__file__).resolve().parents[2];out=root/'fixtures/impala5076'
repo='apache/impala';commit='48a7c10ade6e8dca61350c122de780409e3a4a29'
base='testdata/data/iceberg_test/iceberg_v3/'
chosen={'iceberg_v3_spark_variant','trino_variant','trino_nested_variant','iceberg_v3_variant_mixed','iceberg_v3_variant_multipage','iceberg_v3_variant_one_row_pages','iceberg_v3_variant_orc','iceberg_v3_variant_avro'}
api=f'https://api.github.com/repos/{repo}'
def get(u):return urllib.request.urlopen(u,timeout=45).read()
d=json.loads(get(api+f'/contents/{base.rstrip("/")}?ref={commit}'))
files=[]
for x in d:
 if x['name'] not in chosen:continue
 t=json.loads(get(api+f'/git/trees/{x["sha"]}?recursive=1'));assert not t['truncated']
 for f in t['tree']:
  if f['type']=='blob':files.append(dict(path=base+x['name']+'/'+f['path'],local=x['name']+'/'+f['path'],size=f['size'],sha=f['sha']))
# Selected original notices and format provenance.
for name in ('LICENSE.txt','NOTICE.txt','testdata/data/README'):
 try:
  f=json.loads(get(api+f'/contents/{name}?ref={commit}'))
  if f.get('type')=='file':files.append(dict(path=name,local='provenance/'+name.replace('/','_'),size=f['size'],sha=f['sha']))
 except urllib.error.HTTPError as e:
  if e.code!=404:raise
print(json.dumps(dict(type='inventory',commit=commit,cases=sorted(chosen),files=len(files),bytes=sum(f['size'] for f in files))),flush=True)
assert sum(f['size'] for f in files)<32<<20
def download(f):
 p=out/f['local']
 def valid(b):return len(b)==f['size'] and hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()==f['sha']
 b=p.read_bytes() if p.is_file() else b''
 if not p.is_file() or not valid(b):
  b=get(f'https://raw.githubusercontent.com/{repo}/{commit}/{f["path"]}')
  assert valid(b),f['path']
  p.parent.mkdir(parents=True,exist_ok=True);p.write_bytes(b)
 return dict(type='source',commit=commit,path=f['path'],local=str(p.relative_to(root)),size=len(b),git_blob=f['sha'],sha256=hashlib.sha256(b).hexdigest())
with concurrent.futures.ThreadPoolExecutor(max_workers=6) as ex:
 for f in ex.map(download,files):print(json.dumps(f,sort_keys=True),flush=True)
