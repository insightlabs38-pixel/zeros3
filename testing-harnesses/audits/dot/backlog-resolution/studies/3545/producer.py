import pathlib,sys,os,subprocess,hashlib,json,tempfile,stat
base=pathlib.Path(sys.argv[1]);d=base/'zs-nar3543';root=d/'root';env=dict(os.environ,LD_LIBRARY_PATH=str(root/'usr/lib/x86_64-linux-gnu')+':'+str(root/'usr/lib/nix'),NIX_STORE_DIR=str(d/'store'),NIX_STATE_DIR=str(d/'state'),NIX_LOG_DIR=str(d/'log'),NIX_CONFIG='experimental-features = nix-command\nsubstituters =\n')
def dump(p):return subprocess.check_output([str(root/'usr/bin/nix-store'),'--dump',p],env=env)
def sha(b):return hashlib.sha256(b).hexdigest()
raw=os.fsencode(d/'rawnames');os.makedirs(raw,exist_ok=True)
for name in (b'A',b'z',b'\xc3\xa9',b'\xfe',b'\xff'):
 p=os.path.join(raw,name)
 with open(p,'wb')as f:f.write(b'payload:'+name)
 os.chmod(p,0o644)
link=os.path.join(raw,b'link')
if not os.path.islink(link):os.symlink(b'\xff',link)
deep=d/'deep';deep.mkdir(exist_ok=True);p=deep
for i in range(128):p=p/'d';p.mkdir(exist_ok=True)
(p/'leaf').write_bytes(b'deep canonical leaf\n')
rows=[]
for name,src in [('rawnames',raw),('deep',os.fsencode(deep))]:
 a=dump(src);assert dump(src)==a;out=d/(name+'.nar');out.write_bytes(a)
 with tempfile.TemporaryDirectory(dir=d)as tmp:
  dst=os.fsencode(pathlib.Path(tmp)/'restored');subprocess.run([str(root/'usr/bin/nix-store'),'--restore',dst],env=env,input=a,stderr=subprocess.PIPE,check=True)
  if name=='rawnames':
   assert sorted(os.listdir(src))==sorted(os.listdir(dst));assert os.readlink(os.path.join(dst,b'link'))==b'\xff';assert all(open(os.path.join(src,x),'rb').read()==open(os.path.join(dst,x),'rb').read()for x in os.listdir(src)if x!=b'link')
   actual_names=[x.hex()for x in sorted(os.listdir(dst))]
  else:assert open(os.path.join(dst,*([b'd']*128),b'leaf'),'rb').read()==b'deep canonical leaf\n';actual_names=None
  p=subprocess.run([str(root/'usr/bin/nix'),'nar','ls','--json','--recursive',str(out),'/'],env=env,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
  rows.append(dict(name=name,source=os.fsdecode(src),wire=len(a),wire_sha=sha(a),raw_names=actual_names,depth=128 if name=='deep'else 1,json_exit=p.returncode,json_stdout_sha=sha(p.stdout),json_stderr=p.stderr.decode(errors='replace')))
print(json.dumps(rows,indent=2))
