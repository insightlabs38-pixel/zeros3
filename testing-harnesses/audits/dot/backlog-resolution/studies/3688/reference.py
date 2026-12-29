import pathlib,sys,os,subprocess,json,hashlib,base64,stat,tempfile
base=pathlib.Path(sys.argv[1]);d=base/'zs-nar3543';root=d/'root'
env=dict(os.environ,LD_LIBRARY_PATH=str(root/'usr/lib/x86_64-linux-gnu')+':'+str(root/'usr/lib/nix'),NIX_STORE_DIR=str(d/'store'),NIX_STATE_DIR=str(d/'state'),NIX_LOG_DIR=str(d/'log'),NIX_CONFIG='experimental-features = nix-command git-hashing\nsubstituters =\nbuild-users-group =\n')
nix=root/'usr/bin/nix'
rows=json.load(open('studies/3543/out/result.json'))['rows']+json.load(open('studies/3545/out/result.json'))
selected=[r for r in rows if 'holdout' not in r['name']]
# Exact actual NAR source path witness before hashing. Only use official fixture sources.
out=[]
def git_hash(repo,kind,b,alg):
 h=hashlib.new(alg,kind.encode()+b' '+str(len(b)).encode()+b'\0'+b).hexdigest()
 g=subprocess.check_output(['git','--git-dir',repo,'hash-object','-t',kind,'-w','--stdin'],input=b).strip().decode()
 assert h==g,(kind,h,g)
 return bytes.fromhex(g)
def tree(repo,p,alg,counts):
 st=os.lstat(p);mode=st.st_mode
 if stat.S_ISDIR(mode):
  entries=[]
  for ent in os.scandir(p):
   typ,g,md=tree(repo,ent.path,alg,counts);name=ent.name
   entries.append((name+(b'/' if typ=='tree' else b''),md,typ,g,name))
  entries.sort(key=lambda e:e[0])
  body=b''.join(md+b' '+name+b'\0'+g for _,md,typ,g,name in entries)
  # Git mktree independently serializes the same logical entries, including raw byte names.
  inp=b''.join((b'040000' if md==b'40000' else md)+b' '+typ.encode()+b' '+g.hex().encode()+b'\t'+name+b'\0' for _,md,typ,g,name in reversed(entries))
  git=subprocess.check_output(['git','--git-dir',repo,'mktree','-z'],input=inp).strip()
  got=git_hash(repo,'tree',body,alg);assert git==got.hex().encode()
  counts['dirs']+=1
  if not entries:counts['empty']+=1
  return 'tree',got,b'40000'
 if stat.S_ISLNK(mode):
  b=os.readlink(p);counts['links']+=1;md=b'120000'
 elif stat.S_ISREG(mode):
  b=open(p,'rb').read();counts['files']+=1
  md=b'100755' if mode&stat.S_IXUSR else b'100644';counts['exec']+=md==b'100755'
 else:raise AssertionError('unsupported producer root type')
 return 'blob',git_hash(repo,'blob',b,alg),md
with tempfile.TemporaryDirectory(dir=str(base/'zs-native-stage-tmp'))as temp:
 for alg in ('sha256','sha1'):
  repo=str(pathlib.Path(temp)/alg);subprocess.run(['git','init','--bare','--object-format='+alg,repo],check=True,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
  for r in selected:
   p=os.fsencode(r['source']);nar=d/(r['name']+'.nar');assert hashlib.file_digest(nar.open('rb'),'sha256').hexdigest()==r['wire_sha']
   md=os.lstat(p).st_mode
   positive=stat.S_ISDIR(md) or stat.S_ISREG(md) and not md&stat.S_IXUSR
   proc=subprocess.run([str(nix),'hash','path','--offline','--mode','git','--type',alg,os.fsdecode(p)],env=env,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
   if not positive and proc.returncode!=0:
    out.append(dict(name=r['name'],alg=alg,root_rejected=True,stderr=proc.stderr.decode(errors='replace').strip()));continue
   if proc.returncode!=0:
    out.append(dict(name=r['name'],alg=alg,unsupported=True,stderr=proc.stderr.decode(errors='replace').strip()));continue
   c=dict(dirs=0,files=0,links=0,exec=0,empty=0);typ,g,mode=tree(repo,p,alg,c)
   sri=alg+'-'+base64.b64encode(g).decode();assert proc.stdout.decode().strip()==sri,(r['name'],proc.stdout,sri)
   out.append(dict(name=r['name'],alg=alg,nar_sha=r['wire_sha'],git_hash=g.hex(),kind=typ,counts=c,exact=True,legacy_bare_nonregular_accepted=not positive))
 # Actual official Nix hash/dump of a locally controlled directory that
 # disambiguates file modes inside a parent and retains empty/raw names.
 mode=base/'zs-nix-git3688-mode';mode.mkdir(exist_ok=True);raw=(base/'zs-nix-ca3686/controls/executable').read_bytes()
 for name,permissions in [('plain',0o644),('exec',0o755),('a.c',0o644)]:
  path=mode/name;path.write_bytes(raw);path.chmod(permissions)
 (mode/'a').mkdir(exist_ok=True);(mode/'empty').mkdir(exist_ok=True);(mode/'a'/'z').write_bytes(raw)
 p=mode/'link'
 if p.is_symlink():p.unlink()
 p.symlink_to('target')
 rawname=os.fsencode(mode)+b'/raw-\xfe'
 with open(rawname,'wb')as f:f.write(raw)
 nar=subprocess.check_output([str(root/'usr/bin/nix-store'),'--dump',str(mode)],env=env)
 for alg in ('sha256','sha1'):
  repo=str(pathlib.Path(temp)/alg);c=dict(dirs=0,files=0,links=0,exec=0,empty=0);typ,g,md=tree(repo,os.fsencode(mode),alg,c)
  got=subprocess.check_output([str(nix),'hash','path','--offline','--mode','git','--type',alg,str(mode)],env=env).decode().strip()
  assert got==alg+'-'+base64.b64encode(g).decode() and c['exec']==1 and c['empty']==1
  out.append(dict(name='mode-directory',alg=alg,git_hash=g.hex(),nar_sha=hashlib.sha256(nar).hexdigest(),counts=c,exact=True,official_dump=True))
 for p in [base/'zs-nix-ca3686/controls/executable',base/'zs-nix-ca3686/controls/link']:
  proc=subprocess.run([str(nix),'hash','path','--offline','--mode','git','--type','sha256',str(p)],env=env,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
  if proc.returncode!=0:
   out.append(dict(name=p.name,alg='sha256',root_rejected=True,stderr=proc.stderr.decode(errors='replace').strip()))
  else:
   repo=str(pathlib.Path(temp)/'sha256');c=dict(dirs=0,files=0,links=0,exec=0,empty=0);typ,g,mode=tree(repo,os.fsencode(p),'sha256',c)
   assert proc.stdout.decode().strip()=='sha256-'+base64.b64encode(g).decode(),(p.name,proc.stdout,g.hex())
   out.append(dict(name=p.name,alg='sha256',legacy_bare_nonregular_accepted=True,git_hash=g.hex(),exact=True,mode=mode.decode()))
print(json.dumps(out,indent=2))
