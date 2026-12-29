import pathlib,sys,os,subprocess,hashlib,json,stat,tempfile,shutil
base=pathlib.Path(sys.argv[1]);d=base/'zs-nar3543';root=d/'root';tool=root/'usr/bin';env=dict(os.environ,LD_LIBRARY_PATH=str(root/'usr/lib/x86_64-linux-gnu')+':'+str(root/'usr/lib/nix'),NIX_STORE_DIR=str(d/'store'),NIX_STATE_DIR=str(d/'state'),NIX_LOG_DIR=str(d/'log'),NIX_CONFIG='experimental-features = nix-command\nsubstituters =\n')
for p in ('store','state','log'):(d/p).mkdir(exist_ok=True)
sha=lambda p:hashlib.file_digest(p.open('rb'),'sha256').hexdigest()
def dump(p,save=None):
 with subprocess.Popen([str(tool/'nix-store'),'--dump',str(p)],env=env,stdout=subprocess.PIPE,stderr=subprocess.PIPE) as proc:
  h=hashlib.sha256();n=0;out=save.open('wb') if save is not None else None
  try:
   while b:=proc.stdout.read(1<<16):
    h.update(b);n+=len(b)
    if out:
     if not any(b):out.seek(len(b),1)
     else:out.write(b)
   if out:out.truncate(n)
   assert proc.wait()==0,proc.stderr.read()
  finally:
   if out:out.close()
 return n,h.hexdigest()
def snapshot(p):
 rows=[]
 def walk(q,name):
  s=q.lstat();m=s.st_mode
  if stat.S_ISDIR(m):
   rows.append((name,'directory'));items=sorted(q.iterdir(),key=lambda p:os.fsencode(p.name))
   for x in items:walk(x,name+'/'+x.name)
  elif stat.S_ISLNK(m):rows.append((name,'symlink',os.readlink(q)))
  else:assert stat.S_ISREG(m);rows.append((name,'regular',s.st_size,sha(q),bool(m&stat.S_IXUSR)))
 walk(p,'');return rows
control=d/'control';control.mkdir(exist_ok=True);a=control/'file';a.write_bytes(b'canonical content\n');a.chmod(0o640);so=control/'link'
if not so.is_symlink():so.symlink_to('file')
if not (control/'alias').exists():os.link(a,control/'alias')
metadata=[]
for mode in (0o640,0o644,0o654,0o744):
 a.chmod(mode);os.utime(a,ns=(1610000000000000000+mode,1610000000000000000+mode));os.setxattr(a,'user.narcontrol',str(mode).encode());metadata.append({'mode':oct(mode),'dump':dump(control)})
assert metadata[0]['dump']==metadata[1]['dump']==metadata[2]['dump'] and metadata[3]['dump']!=metadata[0]['dump'];a.chmod(0o640)
sources=[('original',base/'zs-erofs3448/source'),('holdout',base/'zs-erofs3448/hybrid3495-holdout'),('control',control),('root-file',a),('root-link',so)]
rows=[]
for name,p in sources:
 out=d/(name+'.nar');n,h=dump(p,out);assert dump(p)==(n,h)
 nh=subprocess.check_output([str(tool/'nix-hash'),'--type','sha256',str(p)],env=env,text=True).strip();assert nh==h,(name,nh,h)
 with tempfile.TemporaryDirectory(dir=d)as td:
  dst=pathlib.Path(td)/'restored';f=out.open('rb');subprocess.run([str(tool/'nix-store'),'--restore',str(dst)],env=env,stdin=f,stdout=subprocess.DEVNULL,stderr=subprocess.PIPE,check=True);f.close()
  expected=snapshot(p);actual=snapshot(dst);assert actual==expected,(name,len(actual),len(expected))
  restored_alias=None
  if name in ('original','holdout'):restored_alias=(dst/'large.bin').stat().st_ino==(dst/'nested/hard.bin').stat().st_ino;assert not restored_alias
  if name=='control':assert (dst/'file').stat().st_ino!=(dst/'alias').stat().st_ino and 'user.narcontrol' not in os.listxattr(dst/'file')
  rows.append(dict(name=name,source=str(p),wire=n,wire_sha=h,allocated=out.stat().st_blocks*512,paths=len(actual),logical=sum(r[2]for r in actual if r[1]=='regular'),restored_hardlink=restored_alias))
print(json.dumps({'version':subprocess.check_output([str(tool/'nix-store'),'--version'],env=env,text=True).strip(),'rows':rows,'metadata_controls':metadata},indent=2))
