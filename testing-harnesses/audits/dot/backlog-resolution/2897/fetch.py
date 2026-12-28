import hashlib,io,pathlib,sys,tarfile,urllib.request
pin='b9fc194f772e45bb0a1f44b08cbf8697a1384bae'
dest=pathlib.Path(sys.argv[1]);dest.mkdir(parents=True,exist_ok=True)
url='https://api.github.com/repos/samtools/htscodecs/tarball/'+pin
with urllib.request.urlopen(url,timeout=30) as f:b=f.read((16<<20)+1)
assert len(b)<=16<<20
print(pin,len(b),hashlib.sha256(b).hexdigest())
with tarfile.open(fileobj=io.BytesIO(b),mode='r:gz') as t:
 for m in t:
  parts=pathlib.PurePosixPath(m.name).parts
  if not m.isfile() or len(parts)<2 or '..' in parts or parts[0]=='/':continue
  rel=parts[1:]
  if rel[0]!='htscodecs' and rel[-1] not in ('LICENSE','COPYING','README.md'):continue
  p=dest.joinpath(*rel);p.parent.mkdir(parents=True,exist_ok=True);v=t.extractfile(m).read();p.write_bytes(v)
print('source subset only, no installation')
