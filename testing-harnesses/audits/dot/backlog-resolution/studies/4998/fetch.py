"""Download once from official SuiteSparse, verify pinned archive and member bytes."""
import hashlib,io,pathlib,sys,tarfile,urllib.request
p=pathlib.Path(sys.argv[1]);p.mkdir(parents=True,exist_ok=True)
sources=[
 ("Bai/qc324","caa4deef39006491a3c4a60407ab4b2dc55b3ed1ae6593b75577376f120892f1","ab25b98d4050f11fb9f0cd1ddbb39b2040a58fb86b1e39214c953c1c7e014667"),
 ("Bai/mhd1280b","5865086ee7152d8cc5f3a414c6951db2fe90645684bbb92c60cc382550d49c66","0f108240cfe8d83799d1b77a791be55cfb2b4815815579a9ce06e126cba66368"),
 ("QCD/conf5_0-4x4-10","3b0bc5be5331038afc5dcc7b275757ce0179e3e343e1f20cdf100f05daf2a85f","9eab6e83577ef6d1e63a8c572ec9d55d84da088a287c6579f5f846f0c924954c")]
def digest(b):return hashlib.sha256(b).hexdigest()
for pair,archive_sha,source_sha in sources:
 name=pair.split('/')[-1];dest=p/(name+'.source.mtx')
 if dest.exists():
  assert digest(dest.read_bytes())==source_sha
  continue
 arc=p/(name+'.tar.gz')
 if not arc.exists():
  with urllib.request.urlopen('https://suitesparse-collection-website.herokuapp.com/MM/'+pair+'.tar.gz',timeout=60) as f:
   b=f.read(16<<20);assert not f.read(1)
  assert digest(b)==archive_sha;arc.write_bytes(b)
 b=arc.read_bytes();assert digest(b)==archive_sha
 with tarfile.open(fileobj=io.BytesIO(b),mode='r:gz') as t:
  members=[m for m in t.getmembers() if m.isfile() and m.name==name+'/'+name+'.mtx'];assert len(members)==1
  assert members[0].size<64<<20;data=t.extractfile(members[0]).read()
 assert digest(data)==source_sha;dest.write_bytes(data)
