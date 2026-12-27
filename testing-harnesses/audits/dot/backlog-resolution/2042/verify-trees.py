import pathlib,json,urllib.request,concurrent.futures
d=pathlib.Path(__file__).resolve().parent
reports=[]
def verify(p):
 x=json.loads(p.read_text()); reports=[]
 for arm in ('parent','target'):
  a=x[arm];url=f"https://api.github.com/repos/{x['repo']}/git/trees/{a['commit']}?recursive=1"
  with urllib.request.urlopen(urllib.request.Request(url,headers={'User-Agent':'ZeroS3-source-provenance'}),timeout=30) as r:y=json.load(r)
  assert not y.get('truncated'),url
  tree={z['path']:z['sha'] for z in y['tree'] if z['type']=='blob'}
  for f in a['files']:assert tree.get(f['path'])==f['blob'],(url,f['path'])
  reports.append(dict(pair=x['pair'],arm=arm,commit=a['commit'],tree=y['sha'],verified=len(a['files']),url=url))
 return reports
with concurrent.futures.ThreadPoolExecutor(max_workers=3) as ex:
 for r in ex.map(verify,sorted((d/'data').glob('*/manifest.json'))):reports.extend(r)
(d/'tree-receipts.json').write_text(json.dumps(reports,indent=2));print(json.dumps(reports,indent=2))
