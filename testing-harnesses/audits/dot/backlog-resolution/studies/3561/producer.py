import pathlib,sys,os,subprocess,json,hashlib,urllib.parse,tempfile,base64,shutil
base=pathlib.Path(sys.argv[1]);d=base/'zs-nar3543';root=d/'root';env=dict(os.environ,LD_LIBRARY_PATH=str(root/'usr/lib/x86_64-linux-gnu')+':'+str(root/'usr/lib/nix'),NIX_STORE_DIR=str(d/'store'),NIX_STATE_DIR=str(d/'state'),NIX_LOG_DIR=str(d/'log'),NIX_CONFIG='experimental-features = nix-command\nsubstituters =\nbuild-users-group =\n')
tool=root/'usr/bin';r=json.load(open(pathlib.Path(__file__).parent.parent/'3555/out/result.json'));expected={x['store']:x for x in r['objects']}
rows=[]
with tempfile.TemporaryDirectory(dir=d)as tmp:
 t=pathlib.Path(tmp);secret=t/'synthetic-private';public=t/'public'
 subprocess.run([str(tool/'nix-store'),'--generate-binary-cache-key','zeros3-audit-fixture-1',str(secret),str(public)],env=env,stdout=subprocess.PIPE,stderr=subprocess.PIPE,check=True)
 pub=public.read_text().strip();key,pk=pub.split(':');assert key=='zeros3-audit-fixture-1';raw=base64.b64decode(pk,validate=True);assert len(raw)==32
 # OpenSSL's standard Ed25519 SubjectPublicKeyInfo representation.
 (t/'pub.der').write_bytes(bytes.fromhex('302a300506032b6570032100')+raw)
 for codec in ('zstd','none'):
  cache=d/('signed-cache-'+codec)
  if cache.exists():shutil.rmtree(cache)
  url='file://'+str(cache)+'?compression='+codec+'&store='+urllib.parse.quote(str(d/'store'),safe='/')+'&secret-key='+urllib.parse.quote(str(secret),safe='/')
  subprocess.run([str(tool/'nix'),'copy','--offline','--to',url,r['root']],env=env,stdout=subprocess.PIPE,stderr=subprocess.PIPE,check=True)
  objects=[]
  for p in sorted(cache.glob('*.narinfo')):
   txt=p.read_text();f=dict(x.split(': ',1)for x in txt.splitlines());o=expected[f['StorePath']]
   assert f['NarHash']==o['fields']['NarHash'] and f['NarSize']==o['fields']['NarSize'] and f['References'].split()==o['refs']
   sig=f['Sig'];name,enc=sig.split(':');assert name==key;rawsig=base64.b64decode(enc,validate=True);assert len(rawsig)==64
   refs=sorted(str(pathlib.Path(f['StorePath']).parent/x)for x in f['References'].split())
   fp='1;'+f['StorePath']+';'+f['NarHash']+';'+f['NarSize']+';'+','.join(refs)
   (t/'fingerprint').write_bytes(fp.encode());(t/'signature').write_bytes(rawsig)
   cmd=['openssl','pkeyutl','-verify','-pubin','-keyform','DER','-inkey',str(t/'pub.der'),'-rawin','-in',str(t/'fingerprint'),'-sigfile',str(t/'signature')]
   z=subprocess.run(cmd,stdout=subprocess.PIPE,stderr=subprocess.PIPE);assert z.returncode==0,z.stderr
   objects.append(dict(store=f['StorePath'],raw_narinfo=txt,fingerprint_sha256=hashlib.sha256(fp.encode()).hexdigest(),signature=sig,openssl_verified=True))
  assert len(objects)==4;rows.append(dict(codec=codec,objects=objects))
 # Secret exists only in this temporary producer directory, never in the report.
assert [x['signature']for x in rows[0]['objects']]==[x['signature']for x in rows[1]['objects']]
print(json.dumps(dict(public_key=pub,rows=rows),indent=2))
