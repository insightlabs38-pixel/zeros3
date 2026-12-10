from pathlib import Path, PurePosixPath
import hashlib
import os
import subprocess
import tarfile
import tempfile
import time

stage=Path(__file__).resolve().parent
root=stage.parent
families={'git':['git'],'libarchive':['libarchive']}
pins={'git.tar.gz':'3d531799d2cf2cac8e294ec6e3229e07bfca60dc6c783fe69e7712738bef7283','libarchive.tar.gz':'ad5dfe0d9a5999494c445b9bc3271d84160950bb1790cf892fb132f563d036b6'}

def git(repo, *args, data=None, env_extra=None):
 env={**{k:v for k,v in os.environ.items() if not k.startswith('GIT_')},'GIT_CONFIG_NOSYSTEM':'1','GIT_CONFIG_GLOBAL':os.devnull,
      'GIT_AUTHOR_NAME':'ZeroS3 fixture','GIT_AUTHOR_EMAIL':'fixture@invalid.example',
      'GIT_COMMITTER_NAME':'ZeroS3 fixture','GIT_COMMITTER_EMAIL':'fixture@invalid.example',
      'GIT_AUTHOR_DATE':'2022-03-01T00:00:00Z','GIT_COMMITTER_DATE':'2022-03-01T00:00:00Z',
      **(env_extra or {})}
 p=subprocess.run(['git',f'--git-dir={repo}','-c','maintenance.auto=false',*args],input=data,
  stdout=subprocess.PIPE,stderr=subprocess.PIPE,env=env)
 if p.returncode:
  raise RuntimeError((args,p.returncode,p.stderr.decode(errors='replace')))
 return p.stdout

def files(tar):
 for m in tar:
  p=PurePosixPath(m.name)
  parts=p.parts[1:]
  if not m.isfile() or not parts or p.is_absolute() or '\x00' in m.name or '\n' in m.name:
   continue
  if any(x in ('.','..') or x.casefold()=='.git' for x in parts):
   continue
  yield m,'/'.join(parts).encode()

for name,releases in families.items():
 with tempfile.TemporaryDirectory(dir=stage/'tmp',prefix=name+'-') as tmp:
  d=Path(tmp)
  repo=d/'db.git'
  git(repo,'init','--bare','--object-format=sha1')
  previous=None
  for version,tag in enumerate(releases):
   source=root/'ma808'/'inputs'/(tag+'.tar.gz')
   digest=hashlib.sha256(source.read_bytes()).hexdigest()
   assert digest==pins[source.name],(source.name,'archive pin differs')
   print('source',name,tag,digest,flush=True)
   with tempfile.TemporaryDirectory(dir=d,prefix='trees-') as tr:
    records={}
    with tarfile.open(source,'r:gz') as t:
     for i,(m,path) in enumerate(files(t)):
      fp=Path(tr)/str(i)
      file=t.extractfile(m)
      assert file is not None
      fp.write_bytes(file.read())
      records[path]=(str(fp).encode(),b'100755' if m.mode&0o111 else b'100644')
    assert len(records)>100,(name,tag,len(records))
    keys=sorted(records)
    paths=b''.join(records[k][0]+b'\n' for k in keys)
    ids=git(repo,'hash-object','-w','--no-filters','--stdin-paths',data=paths).splitlines()
    assert len(ids)==len(keys)
    idxenv={'GIT_INDEX_FILE':str(d/'index')}
    git(repo,'read-tree','--empty',env_extra=idxenv)
    rows=b''.join(records[k][1]+b' '+hid+b'\t'+k+b'\x00' for k,hid in zip(keys,ids))
    git(repo,'update-index','-z','--index-info',data=rows,env_extra=idxenv)
    tree=git(repo,'write-tree',env_extra=idxenv).strip()
    parents=['-p',previous] if previous else []
    commit=git(repo,'commit-tree',tree.decode(),*parents,data=(name+' release '+tag+'\n').encode()).strip().decode()
    previous=commit
   expected=set(git(repo,'rev-list','--objects','--no-object-names',commit).splitlines())
   for mode in ('ordinary',):
    args=['pack-objects','--stdout','--revs','--threads=1','--window=10','--depth=25','--compression=6','--delta-base-offset']
    if mode=='path-walk':args.append('--path-walk')
    dst=stage/'data'/f'{name}-{version}-{mode}.pack'
    check=dst.with_suffix('.receipt')
    if check.exists():
     saved=check.read_text().split()
     payload=dst.read_bytes()
     assert saved[0]==hashlib.sha256(payload).hexdigest() and int(saved[1])==len(payload)
     elapsed=float(saved[2])
    else:
     t0=time.monotonic()
     payload=git(repo,*args,data=commit.encode()+b'\n')
     elapsed=time.monotonic()-t0
     dst.write_bytes(payload)
     git(repo,'index-pack','--strict',str(dst))
    roster=git(repo,'show-index',data=dst.with_suffix('.idx').read_bytes())
    have={l.split()[1] for l in roster.splitlines()}
    assert expected==have,(name,tag,mode,len(expected),len(have))
    if not check.exists():
     tmp_check=check.with_suffix('.pending')
     tmp_check.write_text(f'{hashlib.sha256(payload).hexdigest()} {len(payload)} {elapsed:.6f}\n')
     tmp_check.replace(check)
    print(f'MA952 fixture={name}-{version}-{mode} objects={len(have)} bytes={len(payload)} sha256={hashlib.sha256(payload).hexdigest()} encode_wall={elapsed:.4f}',flush=True)
