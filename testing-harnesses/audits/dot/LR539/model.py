"""Fixed-page namespace lower-bound model; no engine or format changes."""
from pathlib import Path
import json, urllib.request, sys
ROOTS={
 "curl":("curl/curl","fdb8a789d2b446b77bd7cdd2eff95f6cbc814cf4"),
 "nginx":("nginx/nginx","481d28cb4e04c8096b9b6134856891dc52ecc68f"),
 "jq":("jqlang/jq","4467af7068b1bcd7f882defff6e7ea674c5357f4"),
 "git":("git/git","56332d1945e81bf0745a1e4544f9d23e975bfa93"),
}
TARGET=16<<10
RESTART=16
def uv(n):return max(1,(n.bit_length()+6)//7)
def lcp(a,b):
 for i,(x,y) in enumerate(zip(a,b)):
  if x!=y:return i
 return min(len(a),len(b))
def source():
 if len(sys.argv)>1:
  x=json.loads(Path(sys.argv[1]).read_text())
  for n,v in x.items():assert v['sha']==ROOTS[n][1]
  return {n:v['files'] for n,v in x.items()}
 out={}
 for n,(repo,sha) in ROOTS.items():
  u=f'https://api.github.com/repos/{repo}/git/trees/{sha}?recursive=1'
  with urllib.request.urlopen(u) as r:x=json.load(r)
  assert x['sha']==sha and not x['truncated']
  out[n]=[z['path'] for z in x['tree'] if z['type']=='blob']
 return out
def encode_size(rows,payload,prefix):
 raw=uv(len(prefix))+len(prefix) if prefix is not None else 0
 w=prefix or b''
 prev=b''
 for i,key in enumerate(rows):
  assert key.startswith(w)
  q=key[len(w):]; shared=lcp(prev,q) if i%RESTART else 0
  suf=q[shared:]
  assert w+prev[:shared]+suf==key
  raw+=uv(shared)+uv(len(suf))+uv(payload)+len(suf)+payload
  prev=q
 return raw
def pages(rows,payload):
 page=[];size=0;prev=b''
 for key in rows:
  shared=lcp(prev,key) if len(page)%RESTART else 0
  size+=uv(shared)+uv(len(key)-shared)+uv(payload)+len(key)-shared+payload
  page.append(key);prev=key
  if size>=TARGET:
   yield page
   page=[];size=0
 if page:yield page
def measure(name,keys):
 rows=sorted(x.encode('utf-8') for x in keys)
 assert len(rows)==len(set(rows))
 for size in (45,72,128):
  p=list(pages(rows,size))
  base,allp,cap32=0,0,0
  for block in p:
   pre=block[0][:lcp(block[0],block[-1])]
   overhead=12+4*((len(block)+RESTART-1)//RESTART)+16+len(block[0])
   base+=encode_size(block,size,None)+overhead
   allp+=encode_size(block,size,pre)+overhead
   cap32+=encode_size(block,size,pre[:32])+overhead
  print(f'{name:10} rows={len(rows):5} payload={size:3} pages={len(p):3} stock={base:7} gain_full={(base-allp)/base:8.4%} gain_c32={(base-cap32)/base:8.4%}')
if __name__=='__main__':
 x=source()
 for n,paths in sorted(x.items()):measure(n,['release\0'+p for p in paths])
 measure('4-buckets',[n+'\0'+p for n,paths in sorted(x.items()) for p in paths])
 measure('deep-keys',['releases\0archive/2026-12-11/build/linux/amd64/toolchain-v1.27/sources/'+n+'/'+p for n,paths in sorted(x.items()) for p in paths])
