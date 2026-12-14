from pathlib import Path
import gzip
import hashlib
import sys
from urllib.request import urlopen

p,dst=map(Path,sys.argv[1:])
if p.is_file():
    data=p.read_bytes()
else:
    with urlopen("https://curl.se/download/curl-8.24.0.tar.gz",timeout=30) as r:
        data=r.read(6<<20)  # bounded and checked against the pinned release hash
assert hashlib.sha256(data).hexdigest()=="879678355aba249bff88332d297dae28c606dbd435720faa52d166c2abf15ef4"
tar=gzip.decompress(data)
assert hashlib.sha256(tar).hexdigest()=="7406b98f128d6c0e5fc88457c3f428c4dfbb8a1fbff6f1e4a3bcd106230421db"
data=tar[:4<<20]
dst.write_bytes(data)
print('curl original tar first 4 MiB SHA256:', hashlib.sha256(data).hexdigest())
