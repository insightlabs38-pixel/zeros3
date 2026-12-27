"""Generate exact operation ID shard fixtures from public Django first-parent metadata."""
import json,hashlib,subprocess,sys
from pathlib import Path
root=Path(__file__).parent
repo=Path(sys.argv[1])
pin='bb4be85f88aa6535bcebf2cf2f7ea5661d8b45b5'
def git(*args):return subprocess.check_output(['git','--git-dir='+str(repo),*args],text=True)
assert git('rev-parse',pin).strip()==pin
commits=git('rev-list','--first-parent',pin).splitlines()
assert len(commits)>=8192
for count,label in [(512,'small'),(8192,'large')]:
 old=commits[count-1]
 log=git('-c','core.quotepath=off','log','--first-parent','--reverse','-m','--no-renames','--name-status','--format=@%H %at',old+'..'+pin)
 ids=[];events=[];commit=None;at=None
 for l in log.splitlines():
  if l.startswith('@'):commit,at=l[1:].split();continue
  if not l.strip():continue
  status,name=l.split('\t',1);ids.append(commit+':'+name);events.append(dict(key=name,id=ids[-1],t=int(at),op='delete' if status.startswith('D') else 'put',commit=commit,status=status[0]))
 assert len(ids)==len(set(ids))
 shards=[[] for _ in range(256)]
 for s in ids:shards[hashlib.sha256(s.encode()).digest()[0]].append(s)
 directory=root/('ids-'+label);directory.mkdir(exist_ok=True)
 files={}
 for i,a in enumerate(shards):
  b=''.join(x+'\n' for x in a).encode()
  p=directory/f'{i:02x}.txt';p.write_bytes(b);files[p.name]=hashlib.sha256(b).hexdigest()
 eb=''.join(json.dumps(x,separators=(',',':'))+'\n' for x in events).encode();(root/(label+'-events.jsonl')).write_bytes(eb)
 report=dict(events_sha256=hashlib.sha256(eb).hexdigest(),events_bytes=len(eb),repo='https://github.com/django/django',head=pin,excluded_boundary=old,first_parent_commits=count-1,ids=len(ids),bytes=sum(x.stat().st_size for x in directory.iterdir()),max_shard=max(map(len,shards)),files=files)
 (root/(label+'-manifest.json')).write_text(json.dumps(report,indent=2)+'\n')
 print({k:v for k,v in report.items() if k!='files'})
