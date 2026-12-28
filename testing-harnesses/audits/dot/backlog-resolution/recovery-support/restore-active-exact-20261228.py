#!/usr/bin/env python3
"""Rehydrate a published active-study manifest from a read-only Git checkout.
No branch changes or publication. Preserve mismatched local files rather than
replace them; verified source files are written only into the supplied scratch.
"""
import argparse,hashlib,json,pathlib,subprocess,tarfile
p=argparse.ArgumentParser();p.add_argument('repo',type=pathlib.Path);p.add_argument('commit');p.add_argument('manifest',type=pathlib.Path);p.add_argument('scratch',type=pathlib.Path);p.add_argument('--owner-out',type=pathlib.Path,required=True);a=p.parse_args()
m=json.loads(a.manifest.read_text());root=a.scratch.resolve();root.mkdir(parents=True,exist_ok=True)
def blob(b):return hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()
def git(*x):return subprocess.check_output(['git','-C',str(a.repo),*x])
def safe(s):
 p=pathlib.PurePosixPath(s);assert not p.is_absolute() and '..' not in p.parts;return p
rows={r['remote']:r for r in m['rows']};assert len(rows)==len(m['rows']);assert len({r['local'] for r in rows.values()})==len(rows)
tree={line.split('\t',1)[1]:line.split()[2]for line in git('ls-tree','-r',a.commit).decode().splitlines()}
for remote,r in rows.items():safe(remote);safe(r['local']);assert tree.get(remote)==r['sha'],('remote manifest mismatch',remote,tree.get(remote),r['sha'])
need={};preserved=[]
for remote,r in rows.items():
 f=root.joinpath(*safe(r['local']).parts)
 if f.exists():
  if blob(f.read_bytes())==r['sha']:continue
  preserved.append(str(f));continue
 need[remote]=r
if preserved:raise SystemExit('Existing different local inputs preserved; reconcile exact variant first: '+repr(preserved))
if need:
 proc=subprocess.Popen(['git','-C',str(a.repo),'archive',a.commit,*need],stdout=subprocess.PIPE)
 seen=set()
 with tarfile.open(fileobj=proc.stdout,mode='r|') as t:
  for e in t:
   if e.isdir():continue
   assert e.isfile() and e.name in need,e.name;r=need[e.name];b=t.extractfile(e).read();assert blob(b)==r['sha'];f=root.joinpath(*safe(r['local']).parts);f.parent.mkdir(parents=True,exist_ok=True)
   with f.open('xb')as dst:dst.write(b)
   seen.add(e.name)
 assert proc.wait()==0 and seen==set(need)
owner=git('show',m['owner']+':zeros3.go');assert blob(owner)==m['blob']
if a.owner_out.exists():assert blob(a.owner_out.read_bytes())==m['blob'],'existing different owner source preserved'
else:
 a.owner_out.parent.mkdir(parents=True,exist_ok=True)
 with a.owner_out.open('xb')as f:f.write(owner)
assert all(blob(root.joinpath(*safe(r['local']).parts).read_bytes())==r['sha'] for r in rows.values())
print('Exact active inputs',len(rows),'restored',len(need),'already present',len(rows)-len(need),'owner',m['owner'],m['blob'])
