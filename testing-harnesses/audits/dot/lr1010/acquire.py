"""Fetch only the inert Apache scrubbed footer bytes; no binaries or data pages."""
import hashlib
import json
from pathlib import Path
import subprocess

p=Path(__file__).resolve().parent
data=p/'data';data.mkdir(exist_ok=True)
m=json.loads((p/'manifest.json').read_text())
for e in m['rows']:
    name=e['name']
    assert name.replace('_','').isalnum()
    size=e['size']
    file=data/name
    def check():
        if not file.exists() or file.stat().st_size!=size:return False
        return hashlib.sha1(f'blob {size}\0'.encode()+file.read_bytes()).hexdigest()==e['blob']
    if not check():
        url=f"https://raw.githubusercontent.com/apache/parquet-benchmark/{m['revision']}/footer/{name}"
        subprocess.run(['curl','-fLsS','--max-time','20','--max-filesize',str(size),url,'-o',str(file)],check=True)
        assert check()
    b=file.read_bytes()
    print(name,len(b),b[:8].hex(),b[-8:].hex())
