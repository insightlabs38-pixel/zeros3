import pathlib,sys,os,json,subprocess,hashlib,urllib.parse
base=pathlib.Path(sys.argv[1]);d=base/'zs-nar3543';root=d/'root';env=dict(os.environ,LD_LIBRARY_PATH=str(root/'usr/lib/x86_64-linux-gnu')+':'+str(root/'usr/lib/nix'),NIX_STORE_DIR=str(d/'store'),NIX_STATE_DIR=str(d/'state'),NIX_LOG_DIR=str(d/'log'),NIX_CONFIG='experimental-features = nix-command\nsubstituters =\nbuild-users-group =\n')
tool=root/'usr/bin';fixtures=d/'listing3588-fixtures';fixtures.mkdir(exist_ok=True)
p=fixtures/'unicode-listing';p.mkdir(exist_ok=True)
names=['a&<>"\\','line\nfeed','tab\tfile','separator\u2028\u2029','é-λ-😀','control\x01']
for i,name in enumerate(names):
 q=p/name;q.write_bytes((name+'\n').encode());q.chmod(0o755 if i==1 else 0o644)
link=p/'target-link';link.unlink(missing_ok=True);link.symlink_to('a&<>"\\')
empty=p/'empty';empty.mkdir(exist_ok=True)
bad=fixtures/'raw-byte-listing';bad.mkdir(exist_ok=True);f=os.open(os.fsencode(bad)+b'/bad\xff',os.O_WRONLY|os.O_CREAT|os.O_TRUNC,0o644);os.write(f,b'raw-byte-name');os.close(f)
rows=[]
for name,host in [('valid',p),('raw-name',bad)]:
 st=subprocess.check_output([str(tool/'nix-store'),'--add',str(host)],env=env).decode().strip()
 nar=subprocess.check_output([str(tool/'nix-store'),'--dump',st],env=env);narpath=fixtures/(name+'.nar');narpath.write_bytes(nar)
 cache=d/f'listing3588-{name}';cache.mkdir(exist_ok=True)
 uri='file://'+str(cache)+'?compression=none&write-nar-listing=true&store='+urllib.parse.quote(str(d/'store'),safe='/')
 r=subprocess.run([str(tool/'nix'),'copy','--offline','--to',uri,st],env=env,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
 listings=list(cache.glob('*.ls'));record=dict(name=name,store=st,nar=str(narpath),nar_sha=hashlib.sha256(nar).hexdigest(),nar_bytes=len(nar),copy_exit=r.returncode,listings=len(listings))
 if name=='valid':
  assert r.returncode==0 and len(listings)==1
  raw=listings[0].read_bytes();x=json.loads(raw);assert x['version']==1 and set(x['root']['entries'])==set(names+['target-link','empty'])
  assert x['root']['entries']['line\nfeed']['executable']==True
  record.update(listing=str(listings[0]),listing_text=raw.decode(),listing_sha=hashlib.sha256(raw).hexdigest(),json_utf8_canonical=raw==json.dumps(x,ensure_ascii=False,sort_keys=True,separators=(',',':')).encode())
 else:
  record.update(stderr=r.stderr.decode(errors='replace')[-500:])
  if listings:record.update(listing_bytes=listings[0].read_bytes().hex())
 rows.append(record)
print(json.dumps(rows,indent=2,ensure_ascii=True))
