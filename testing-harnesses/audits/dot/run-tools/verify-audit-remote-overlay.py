import json, subprocess, re,sys, hashlib
from pathlib import Path
commit=sys.argv[1]
assert re.fullmatch('[0-9a-f]{40}',commit)
url='https://api.github.com/repos/insightlabs38-pixel/zeros3/git/'
def get(path):
 return json.loads(subprocess.check_output(['curl','-fsSL','--compressed','--max-time','50','--max-filesize','52000000',url+path]))
q=get('commits/'+commit)
assert q['sha']==commit
tree=q['tree']['sha']
for p in ('testing-harnesses','audits','dot'):
 q=get('trees/'+tree)
 assert q['sha']==tree and not q['truncated']
 tree=next(x['sha'] for x in q['tree'] if x['path']==p and x['type']=='tree')
q=get('trees/'+tree+'?recursive=1')
assert q['sha']==tree and not q['truncated']
remote={x['path']:x['sha'] for x in q['tree'] if x['type']=='blob'}
raw=Path('recovery-pack-audit/queue-inputs.json').read_bytes()
assert remote['recovery-pack-audit/queue-inputs.json']==hashlib.sha1(f'blob {len(raw)}\0'.encode()+raw).hexdigest()
local=json.loads(raw)['inputs']
n=0
bad=[]
for p,e in local.items():
 d=p.split('/')[0]
 if e.get('source')!=p or '/upstream/' in p or '/src/' in p:continue
 active=re.fullmatch('(ma|lr)([0-9]+)',d)
 if active is None or int(active[2])<(3382 if active[1]=='ma' else 917):continue
 n+=1
 if remote.get(p)!=e['blob']:bad.append((p,e['blob'],remote.get(p)))
print(json.dumps(dict(commit=commit,remoteAuditBlobs=len(remote),directCurrentEntries=n,differences=len(bad),samples=bad[:35]),indent=2))
raise SystemExit(bool(bad))
