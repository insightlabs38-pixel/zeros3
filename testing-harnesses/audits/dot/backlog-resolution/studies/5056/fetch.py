from pathlib import Path
import urllib.request,json,hashlib,concurrent.futures
root=Path(__file__).resolve().parents[2];out=root/'fixtures/iceberg5056'
repo='duckdb/duckdb-iceberg';commit='37a7a200f71de0c390e647ff7d899190bf3aea53'
base='data/persistent/iceberg_verification/v3/'
t=json.load(urllib.request.urlopen(f'https://api.github.com/repos/{repo}/git/trees/{commit}?recursive=1',timeout=30))
assert not t['truncated']
dirs=sorted(set(x['path'][len(base):].split('/')[0] for x in t['tree'] if x['type']=='blob' and x['path'].startswith(base)))
print(json.dumps(dict(type='upstream_cases',commit=commit,cases=dirs)),flush=True)
chosen=['initial-default-parquet-data']
allf=[x for x in t['tree'] if x['type']=='blob' and x['path'].startswith(base) and x['path'][len(base):].split('/')[0] in chosen]
allf += [x for x in t['tree'] if x['type']=='blob' and x['path'] in ('LICENSE','LICENSE.md','NOTICE','NOTICE.md')]
def load(x):
 p=x['path'];r=urllib.request.urlopen(f'https://raw.githubusercontent.com/{repo}/{commit}/{p}',timeout=40).read()
 assert len(r)==x['size'] and hashlib.sha1(b'blob '+str(len(r)).encode()+b'\0'+r).hexdigest()==x['sha'],p
 target=out/(p[len(base):] if p.startswith(base) else p)
 target.parent.mkdir(parents=True,exist_ok=True);target.write_bytes(r)
 return dict(type='source',repo=repo,commit=commit,path=p,local=str(target.relative_to(root)),size=len(r),git_blob=x['sha'],sha256=hashlib.sha256(r).hexdigest())
with concurrent.futures.ThreadPoolExecutor(max_workers=6) as ex:
 for x in ex.map(load,allf):print(json.dumps(x,sort_keys=True),flush=True)
