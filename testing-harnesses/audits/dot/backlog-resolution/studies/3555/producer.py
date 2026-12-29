import pathlib,sys,os,subprocess,json,hashlib,urllib.parse,shutil
base=pathlib.Path(sys.argv[1]);d=base/'zs-nar3543';root=d/'root';env=dict(os.environ,LD_LIBRARY_PATH=str(root/'usr/lib/x86_64-linux-gnu')+':'+str(root/'usr/lib/nix'),NIX_STORE_DIR=str(d/'store'),NIX_STATE_DIR=str(d/'state'),NIX_LOG_DIR=str(d/'log'),NIX_CONFIG='experimental-features = nix-command\nsubstituters =\nbuild-users-group =\n')
tool=root/'usr/bin';call=lambda *a:subprocess.check_output([str(tool/a[0]),*map(str,a[1:])],env=env).decode().strip()
source=json.load(open(pathlib.Path(__file__).parent.parent/'3550/out/result.json'))['source']
def text(name,refs):
 expr='toString (builtins.toFile '+json.dumps(name)+' ('+ ' + '.join(['"reference graph "+ "\\n"']+[f'toString (builtins.storePath {json.dumps(ref)}) + "\\n"'for ref in refs])+'))'
 return call('nix','eval','--offline','--impure','--raw','--expr',expr)
left=text('diamond-left',[source,source]);right=text('diamond-right',[source]);top=text('diamond-root',[left,right]);expected={source:[],left:[source],right:[source],top:sorted([left,right])}
for p,refs in expected.items():assert sorted(call('nix-store','--query','--references',p).splitlines())==refs
closure=sorted(call('nix-store','--query','--requisites',top).splitlines());assert closure==sorted(expected)
alphabet='0123456789abcdfghijklmnpqrsvwxyz'
def nix32(b):
 n=int.from_bytes(b,'little');return ''.join(alphabet[(n>>(5*i))&31]for i in reversed(range((len(b)*8+4)//5)))
def sha(b):return hashlib.sha256(b).hexdigest()
allrows=[]
for suffix in ('a','b'):
 cache=d/('diamond-cache-'+suffix)
 if cache.exists():shutil.rmtree(cache)
 url='file://'+str(cache)+'?compression=zstd&store='+urllib.parse.quote(str(d/'store'),safe='/')
 subprocess.run([str(tool/'nix'),'copy','--offline','--to',url,top],env=env,check=True,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
 rows=[]
 for p in sorted(cache.glob('*.narinfo')):
  text=p.read_text();fields=dict(x.split(': ',1)for x in text.splitlines());store=fields['StorePath'];assert store in expected;refs=fields['References'].split();assert refs==sorted(pathlib.Path(x).name for x in expected[store])
  wire=(cache/fields['URL']).read_bytes();raw=subprocess.check_output(['zstd','-dc',str(cache/fields['URL'])]);assert raw==subprocess.check_output([str(tool/'nix-store'),'--dump',store],env=env)
  assert fields['FileHash']=='sha256:'+nix32(hashlib.sha256(wire).digest())and fields['NarHash']=='sha256:'+nix32(hashlib.sha256(raw).digest())
  rows.append(dict(store=store,refs=refs,fields=fields,raw_narinfo=text,wire_sha=sha(wire),nar_sha=sha(raw),wire_bytes=len(wire),nar_bytes=len(raw)))
 assert sorted(x['store']for x in rows)==closure;allrows.append(rows)
assert allrows[0]==allrows[1]
print(json.dumps(dict(root=top,source=source,left=left,right=right,closure=closure,objects=allrows[0],edges=sum(len(x)for x in expected.values())),indent=2))
