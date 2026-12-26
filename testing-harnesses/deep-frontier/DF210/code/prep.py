import os,subprocess,sys,hashlib,sqlite3,zipfile,glob,shutil
os.chdir(sys.argv[1])  # holds n1 n2 s1 s2 d1 d2: the wheels of HOLDOUT.md, by pip download
os.makedirs('c',exist_ok=True); os.makedirs('x',exist_ok=True)
def un(d):
    if not os.path.isdir('x/'+d):
        zipfile.ZipFile(glob.glob(d+'/*.whl')[0]).extractall('x/'+d)
for d in ('n1','n2','s1','s2','d1','d2'): un(d)
sh=lambda *a,**k: subprocess.run(a,check=True,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL,**k)
for i,d in ((1,'n1'),(2,'n2')):
    sh('tar','--sort=name','--mtime=@0','--owner=0','--group=0','--numeric-owner','-cf',f'c/tar{i}','-C','x/'+d,'.')
def files(d): return {os.path.relpath(os.path.join(r,f),'x/'+d):os.path.join(r,f) for r,_,l in os.walk('x/'+d) for f in l}
f1,f2=files('s1'),files('s2')
big=max((k for k in f1 if '.so' in k and k in f2 and 'libs' not in k),key=lambda k:os.path.getsize(f1[k]))
print('so',big)
shutil.copy(f1[big],'c/so1'); shutil.copy(f2[big],'c/so2')
env=dict(os.environ,E2FSPROGS_FAKE_TIME='1700000000')
if os.path.exists('c/img1'): os.remove('c/img1')
sh('truncate','-s','512M','c/img1')
sh('mke2fs','-q','-t','ext4','-O','^has_journal','-E','hash_seed=11111111-2222-3333-4444-555555555555','-U','11111111-2222-3333-4444-555555555555','-d','x/d1','c/img1',env=env)
sh('cp','--sparse=always','c/img1','c/img2')
a,b=files('d1'),files('d2')
cmd=[]; made=set()
rd=lambda p: open(p,'rb').read()
for k in sorted(set(a)|set(b)):
    if k in a and k in b and rd(a[k])==rd(b[k]): continue
    if k in a: cmd.append(f'rm "/{k}"')
    if k in b:
        d=os.path.dirname(k); parts=[]
        while d and not os.path.isdir('x/d1/'+d) and d not in made: parts.append(d); made.add(d); d=os.path.dirname(d)
        cmd+= [f'mkdir "/{p}"' for p in reversed(parts)]+[f'write "{os.path.abspath(b[k])}" "/{k}"']
open('cmds','w').write('\n'.join(cmd)+'\n'); print('changed files',len(cmd))
subprocess.run(['debugfs','-w','-f','cmds','c/img2'],check=True,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL,env=env)
print('e2fsck',subprocess.run(['e2fsck','-fn','c/img2'],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL).returncode)
if os.path.exists('c/db1'): os.remove('c/db1')
def rows(f): return [(k,len(d:=rd(p)),hashlib.sha256(d).hexdigest(),d) for k,p in sorted(f.items())]
c=sqlite3.connect('c/db1'); c.execute('create table f(name text primary key,size int,sha text,body blob)'); c.executemany('insert into f values(?,?,?,?)',rows(a)); c.commit(); c.close()
shutil.copy('c/db1','c/db2')
c=sqlite3.connect('c/db2'); have=dict(c.execute('select name,sha from f'))
for n in set(have)-set(b): c.execute('delete from f where name=?',(n,))
for r in rows(b):
    if have.get(r[0])!=r[2]: c.execute('insert or replace into f values(?,?,?,?)',r)
c.commit(); c.close()
for f in sorted(os.listdir('c')): st=os.stat('c/'+f); print(f,st.st_size,st.st_blocks*512)
