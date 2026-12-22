# Reproduce the ordinary revisioned text content (exact commit times from TSV).
import pathlib, subprocess, random, os, sys
root=pathlib.Path(sys.argv[1]);root.mkdir(parents=True,exist_ok=True)
dates=pathlib.Path(sys.argv[2]).read_text().splitlines()
def git(*args, env=None):
    return subprocess.run(['git','-C',str(root),*args],env=env,check=True,stdout=subprocess.PIPE,stderr=subprocess.PIPE).stdout
git('init','-q');git('config','user.name','Local fixture');git('config','user.email','fixture@local.invalid')
r=random.Random(553)
lines=[f"{i:06d}|{r.getrandbits(64):016x}|fixture row for data model version control\n" for i in range(40000)]
for version,date in enumerate(dates):
    for _ in range(180):
        idx=r.randrange(len(lines));lines[idx]=f"{idx:06d}|{r.getrandbits(64):016x}|fixture row for revision {version:02d}\n"
    (root/'series.txt').write_text(''.join(lines))
    (root/'summary.txt').write_text(f"fixture revision {version}\n")
    _,ad,cd,_=date.split(' ',3)
    env=dict(os.environ,GIT_AUTHOR_DATE=ad,GIT_COMMITTER_DATE=cd)
    git('add','series.txt','summary.txt');git('commit','-qm',f'Fixture revision {version}',env=env)
git('repack','-a','-d','--window=16','--depth=16')
