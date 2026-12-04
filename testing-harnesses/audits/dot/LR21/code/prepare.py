#!/usr/bin/env python3
"""Make authentic, immutable collections of git path+blob records."""
import hashlib,subprocess,sys
from pathlib import Path
repo,pin,split,skip,count=sys.argv[1:]
assert split in ('dev','holdout')
def git(*a):
 return subprocess.check_output(['git','-C',repo,*a])
p=Path('fixtures')/split;p.mkdir(parents=True,exist_ok=True)
history=git('log','--first-parent','--skip='+skip,'-n',count,'--format=%H:%T',pin).decode().split()[::-1]
distinct={}
for x in history:
 commit,tree=x.split(':')
 distinct[tree]=commit
commits=list(distinct.values())
if len(commits)<14: raise ValueError(f'not enough distinct first-parent revisions: {len(commits)}')
if len(commits)>24:
 commits=[commits[i*(len(commits)-1)//23] for i in range(24)]
seen=set();rows=[]
for sha in commits:
 raw=git('ls-tree','-z','-r','--full-tree',sha)
 sha_file=hashlib.sha256(raw).hexdigest()
 if sha_file in seen: continue
 seen.add(sha_file); name=f'{len(rows):03d}.tree'
 (p/name).write_bytes(raw)
 rows.append((str(len(rows)),name,sha,str(raw.count(b'\x00')),sha_file))
if len(rows)<12: raise ValueError('too few distinct immutable trees')
(p/'receipts.tsv').write_text('ordinal\tfile\tcommit\tpaths\tsha256\n'+''.join('\t'.join(x)+'\n' for x in rows))
