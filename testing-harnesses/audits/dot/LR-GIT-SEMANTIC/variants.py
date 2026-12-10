from pathlib import Path
import hashlib,os,subprocess,tempfile

stage=Path(__file__).resolve().parent
root=stage.parent
source=root/'lr-git-path'/'data'
env={k:v for k,v in os.environ.items() if not k.startswith('GIT_')}
env.update({'GIT_CONFIG_NOSYSTEM':'1','GIT_CONFIG_GLOBAL':os.devnull})
def git(repo,*args,data=None):
 p=subprocess.run(['git',f'--git-dir={repo}','-c','maintenance.auto=false',*args],input=data,stdout=subprocess.PIPE,stderr=subprocess.PIPE,env=env)
 if p.returncode:raise RuntimeError((args,p.stderr.decode(errors='replace')))
 return p.stdout

for fam in ('curl','nginx','jq'):
 original=source/f'{fam}-2-ordinary.pack'
 receipt=original.with_suffix('.receipt').read_text().split()[0]
 payload=original.read_bytes()
 assert hashlib.sha256(payload).hexdigest()==receipt
 with tempfile.TemporaryDirectory(dir=stage/'tmp',prefix=fam+'-') as d:
  repo=Path(d)/'fixture.git';git(repo,'init','--bare','--object-format=sha1')
  rh=git(repo,'index-pack','--strict','--stdin',data=payload).decode().split()[-1]
  idx=repo/'objects'/'pack'/f'pack-{rh}.idx'
  verified=git(repo,'verify-pack','--verbose',str(idx))
  commits={r.split()[0] for r in verified.splitlines() if len(r.split())>=5 and r.split()[1]==b'commit'}
  assert len(commits)==3,(fam,commits)
  parent=set()
  for cid in commits:
   body=git(repo,'cat-file','-p',cid.decode())
   parent.update(l.split()[1] for l in body.splitlines() if l.startswith(b'parent '))
  tips=commits-parent;assert len(tips)==1
  tip=tips.pop()
  expected=set(git(repo,'rev-list','--objects','--no-object-names',tip.decode()).splitlines())
  for level in (1,9):
   path=stage/'data'/f'{fam}-lvl{level}.pack'
   mark=path.with_suffix('.receipt')
   if mark.exists():
    recorded=mark.read_text().split()
    b=path.read_bytes()
    assert hashlib.sha256(b).hexdigest()==recorded[0] and len(b)==int(recorded[1])
   else:
    b=git(repo,'pack-objects','--stdout','--revs','--threads=1','--window=10','--depth=25','--delta-base-offset','--no-reuse-object','--no-reuse-delta',f'--compression={level}',data=tip+b'\n')
    path.write_bytes(b)
    git(repo,'index-pack','--strict',str(path))
   have={l.split()[1] for l in git(repo,'show-index',data=path.with_suffix('.idx').read_bytes()).splitlines()}
   assert have==expected,(fam,level,len(have),len(expected))
   if not mark.exists():mark.write_text(f'{hashlib.sha256(b).hexdigest()} {len(b)}\n')
   print(f'LRGITSEM family={fam} level={level} objects={len(have)} raw={len(b)} sha256={hashlib.sha256(b).hexdigest()}',flush=True)
