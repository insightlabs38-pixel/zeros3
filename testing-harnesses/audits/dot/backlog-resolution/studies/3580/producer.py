import pathlib,sys,os,json,hashlib,subprocess,urllib.parse,shutil
base=pathlib.Path(sys.argv[1]);d=base/'zs-nar3543';root=d/'root';env=dict(os.environ,LD_LIBRARY_PATH=str(root/'usr/lib/x86_64-linux-gnu')+':'+str(root/'usr/lib/nix'),NIX_STORE_DIR=str(d/'store'),NIX_STATE_DIR=str(d/'state'),NIX_LOG_DIR=str(d/'log'),NIX_CONFIG='experimental-features = nix-command\nsubstituters =\nbuild-users-group =\n')
tool=root/'usr/bin';call=lambda *a:subprocess.check_output([str(tool/a[0]),*map(str,a[1:])],env=env).decode().strip()
source=json.load(open(pathlib.Path(__file__).parent.parent/'3550/out/result.json'))['source']
expr='let base = builtins.storePath '+json.dumps(source)+'; nodes = builtins.genList (i: builtins.toFile ("fanout3580-" + toString i) ("reference " + toString i + " " + toString base)) 40; top = builtins.toFile "fanout3580-root" (builtins.concatStringsSep "\\n" (map toString nodes)); in toString top'
top=call('nix','eval','--offline','--impure','--raw','--expr',expr)
closure=sorted(call('nix-store','--query','--requisites',top).splitlines());assert len(closure)==42 and source in closure
refs={p:sorted(call('nix-store','--query','--references',p).splitlines())for p in closure}
assert len(refs[top])==40 and all(refs[p]==[source] for p in refs[top]) and not refs[source]
path=d/'fanout3580-raw';path.mkdir(exist_ok=True)
rows=[]
for i,p in enumerate(closure):
 raw=subprocess.check_output([str(tool/'nix-store'),'--dump',p],env=env)
 f=path/f'{i}.nar';f.write_bytes(raw)
 rows.append(dict(store=p,refs=refs[p],raw=str(f),size=len(raw),sha=hashlib.sha256(raw).hexdigest()))
print(json.dumps(dict(root=top,objects=rows,edges=sum(map(len,refs.values()))),indent=2))
