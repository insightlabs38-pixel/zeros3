import urllib.request,pathlib,hashlib,zipfile,sys
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True)
url='https://files.pythonhosted.org/packages/4d/f6/597cd0566f90b33428d6979f2967ac7ff1f7be0631e72c3a170dd966a98a/pyjpegls-1.5.1-cp312-cp312-manylinux_2_17_x86_64.manylinux2014_x86_64.whl'
sha='5e8c7257bfd1700d563c4fdc60a8794519e00da21798221d964271bc5a027a49'
p=root/'pyjpegls-1.5.1-cp312-cp312-manylinux_2_17_x86_64.manylinux2014_x86_64.whl'
if not p.is_file():p.write_bytes(urllib.request.urlopen(url,timeout=30).read())
assert hashlib.sha256(p.read_bytes()).hexdigest()==sha
target=root/'vendor';target.mkdir(exist_ok=True)
with zipfile.ZipFile(p) as z:z.extractall(target)
print(sha,p.stat().st_size,p.name)
