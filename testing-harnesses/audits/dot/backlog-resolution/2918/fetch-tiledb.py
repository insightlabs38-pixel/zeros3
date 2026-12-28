import hashlib,io,pathlib,sys,urllib.request,zipfile
url='https://files.pythonhosted.org/packages/92/d2/2f6866933e7ca179324ae57256a8962cbca580d5aeee114f07f10f062bd6/tiledb-0.36.1-cp312-cp312-manylinux_2_28_x86_64.whl'
sha='a7fed2a59102a32adfd872924d3eaaa3993c829aeac55ad8abab31bc8185f291'
dest=pathlib.Path(sys.argv[1]);dest.mkdir(parents=True,exist_ok=True)
with urllib.request.urlopen(url,timeout=60) as f:b=f.read(18701678)
assert len(b)==18701677 and hashlib.sha256(b).hexdigest()==sha
with zipfile.ZipFile(io.BytesIO(b)) as z:
 total=sum(x.file_size for x in z.infolist());assert total<150<<20
 for x in z.infolist():
  p=pathlib.PurePosixPath(x.filename);assert not p.is_absolute() and '..' not in p.parts
  if not x.is_dir():
   dest.joinpath(*p.parts).parent.mkdir(parents=True,exist_ok=True)
   dest.joinpath(*p.parts).write_bytes(z.read(x))
 print('pinned TileDB Python wheel',sha,len(b),'unpacked',total)
