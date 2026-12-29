import pathlib,sys,os,json,subprocess,hashlib,urllib.parse,stat
base=pathlib.Path(sys.argv[1]);d=base/'zs-nar3543';root=d/'root';env=dict(os.environ,LD_LIBRARY_PATH=str(root/'usr/lib/x86_64-linux-gnu')+':'+str(root/'usr/lib/nix'),NIX_STORE_DIR=str(d/'store'),NIX_STATE_DIR=str(d/'state'),NIX_LOG_DIR=str(d/'log'),NIX_CONFIG='experimental-features = nix-command\nsubstituters =\nbuild-users-group =\n')
wide=json.load(open(pathlib.Path(__file__).parent.parent/'3580/out/producers.json'))['root']
rows=[]
for codec in ('none','zstd'):
 cache=d/f'listing3587-{codec}';cache.mkdir(exist_ok=True)
 uri='file://'+str(cache)+'?compression='+codec+'&write-nar-listing=true&store='+urllib.parse.quote(str(d/'store'),safe='/')
 subprocess.run([str(root/'usr/bin/nix'),'copy','--offline','--to',uri,wide],env=env,check=True,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
 for idx in sorted(cache.glob('*.ls')):
  raw=idx.read_bytes();parsed=json.loads(raw);narinfo=idx.with_suffix('.narinfo');fields=dict(line.split(': ',1)for line in narinfo.read_text().splitlines());data=(cache/fields['URL']).read_bytes();nar=data if codec=='none' else subprocess.check_output(['zstd','-dc'],input=data)
  nodes=[]
  def visit(x,path):
   row=dict(path=path,type=x['type'])
   orig=pathlib.Path(fields['StorePath'])/path if path else pathlib.Path(fields['StorePath'])
   st=orig.lstat()
   if x['type']=='directory':assert stat.S_ISDIR(st.st_mode) and set(x['entries'])=={p.name for p in orig.iterdir()}
   elif x['type']=='regular':assert stat.S_ISREG(st.st_mode) and x['size']==st.st_size and bool(x.get('executable',False))==bool(st.st_mode&stat.S_IXUSR)
   elif x['type']=='symlink':assert stat.S_ISLNK(st.st_mode) and x['target']==os.readlink(orig)
   if x['type']=='directory':
    for key,val in sorted(x['entries'].items()):visit(val,path+'/'+key if path else key)
   elif x['type']=='regular':
    row.update(size=x['size'],offset=x.get('narOffset'),executable=x.get('executable',False))
    if row['offset'] is not None:
     start=row['offset'];n=row['size'];assert start>=0 and start+n<=len(nar)
     orig=pathlib.Path(fields['StorePath'])/path if path else pathlib.Path(fields['StorePath'])
     assert nar[start:start+n]==orig.read_bytes()
   elif x['type']=='symlink':row['target']=x['target']
   nodes.append(row)
  visit(parsed['root'],'')
  if fields['StorePath'].endswith('-source'):
   original=json.load(open(pathlib.Path(__file__).parent.parent/'3544/out/entries.json'))['original']
   flat={}
   for n in nodes:
    q={k:v for k,v in n.items()if k!='path'}
    if 'offset' in q:q['narOffset']=q.pop('offset')
    flat['/'+n['path']]=q
   assert flat==original
  rows.append(dict(codec=codec,store=fields['StorePath'],file=idx.name,listing_bytes=len(raw),listing_sha=hashlib.sha256(raw).hexdigest(),nar_bytes=len(nar),nar_sha=hashlib.sha256(nar).hexdigest(),version=parsed.get('version'),nodes=len(nodes),regular=sum(x['type']=='regular'for x in nodes),with_offset=sum(x.get('offset')is not None for x in nodes),types=sorted(set(x['type']for x in nodes))))
assert len(rows)==84
for x in [r for r in rows if r['codec']=='none']:
 q=next(r for r in rows if r['codec']=='zstd' and r['store']==x['store']);assert x['listing_sha']==q['listing_sha'] and x['nar_sha']==q['nar_sha']
print(json.dumps(rows,indent=2))
