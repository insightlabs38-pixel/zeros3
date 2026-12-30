import urllib.request,pathlib,hashlib,zipfile,sys
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True)
url='https://files.pythonhosted.org/packages/46/e0/60466c6d712dad2cf807df315e39863e91609ffd1064ecb835994460bbda/pydicom-3.0.2-py3-none-any.whl'
sha='abf971a5440f84dbaf42c4b6758e30e62480902584f8b270b9a5d146e278a07b'
p=root/'pydicom-3.0.2-py3-none-any.whl'
if not p.is_file():p.write_bytes(urllib.request.urlopen(url,timeout=30).read())
assert hashlib.sha256(p.read_bytes()).hexdigest()==sha
target=root/'vendor';target.mkdir(exist_ok=True)
with zipfile.ZipFile(p) as z:z.extractall(target)
print(sha,p.stat().st_size,p.name)
