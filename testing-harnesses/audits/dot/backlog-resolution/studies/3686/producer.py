import pathlib,sys,os,subprocess,json,hashlib,urllib.parse,shutil
base=pathlib.Path(sys.argv[1]);d=base/'zs-nar3543';root=d/'root'
env=dict(os.environ,LD_LIBRARY_PATH=str(root/'usr/lib/x86_64-linux-gnu')+':'+str(root/'usr/lib/nix'),NIX_STORE_DIR=str(d/'store'),NIX_STATE_DIR=str(d/'state'),NIX_LOG_DIR=str(d/'log'),NIX_CONFIG='experimental-features = nix-command\nsubstituters =\nbuild-users-group =\n')
tool=root/'usr/bin';call=lambda *a:subprocess.check_output([str(tool/a[0]),*map(str,a[1:])],env=env)
src=json.load(open('/tmp/zs-resume/studies/3563/out/result.json'));out=base/'zs-nix-ca3686';out.mkdir(exist_ok=True)
cache=out/'cache';cache.mkdir(exist_ok=True)
url='file://'+str(cache)+'?compression=none&store='+urllib.parse.quote(str(d/'store'),safe='/')
paths=[x['store_path'] for x in src]
subprocess.run([str(tool/'nix'),'copy','--offline','--to',url,*paths],env=env,check=True,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
alphabet='0123456789abcdfghijklmnpqrsvwxyz'
def nix32(b):
 n=int.from_bytes(b,'little');return ''.join(alphabet[(n>>(5*i))&31]for i in reversed(range((len(b)*8+4)//5)))
def sha(b):return hashlib.sha256(b).hexdigest()
records=[]
for r in src:
 p=pathlib.Path(r['store_path']);f=cache/(p.name[:32]+'.narinfo');text=f.read_text();m=dict(x.split(': ',1)for x in text.splitlines());assert m['StorePath']==str(p) and m['CA']==r['ca'];assert m['References'].split()==sorted(r['references']);wire=(cache/m['URL']).read_bytes();nar=call('nix-store','--dump',p);assert wire==nar
 assert m['FileHash']=='sha256:'+nix32(hashlib.sha256(wire).digest()) and m['NarHash']=='sha256:'+nix32(hashlib.sha256(nar).digest());assert int(m['FileSize'])==len(wire) and int(m['NarSize'])==len(nar)
 raw=None
 if not m['CA'].startswith('fixed:r:'):assert p.is_file() and not p.stat().st_mode&0o100;raw=p.read_bytes();assert m['CA'].split(':')[-1]==nix32(hashlib.sha256(raw).digest())
 elif m['CA'].startswith('fixed:r:'):assert m['CA'].split(':')[-1]==nix32(hashlib.sha256(nar).digest())
 records.append(dict(path=str(p),narinfo=str(f),nar=str(cache/m['URL']),nar_sha=sha(nar),nar_size=len(nar),raw_sha=sha(raw) if raw is not None else None,raw_size=len(raw) if raw is not None else None,fields=m))
flat=next(x for x in records if x['fields']['CA'].startswith('fixed:sha256:'));raw=pathlib.Path(flat['path']).read_bytes();controls=out/'controls';controls.mkdir(exist_ok=True)
exe=controls/'executable';exe.write_bytes(raw);exe.chmod(0o755)
other=controls/'different';other.write_bytes(raw+b'changed');other.chmod(0o644)
directory=controls/'directory';directory.mkdir(exist_ok=True);(directory/'file').write_bytes(raw)
ln=controls/'link'
if ln.is_symlink():ln.unlink()
ln.symlink_to('target')
neg=[]
for p in [exe,other,directory,ln]:
 nar=call('nix-store','--dump',p);f=out/(p.name+'.nar');f.write_bytes(nar);neg.append(dict(name=p.name,nar=str(f),sha=sha(nar),size=len(nar),same_raw=p==exe))
print(json.dumps(dict(records=records,negative_official_dumps=neg),indent=2))
