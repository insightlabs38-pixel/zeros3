from pathlib import Path
from hashlib import sha256
import shutil, tarfile
root=Path(__file__).resolve().parent
cases=[('curl-8.14.1','lr430/inputs/curl-8.14.1.tar.gz'),
       ('nginx-1.28.0','lr430/inputs/nginx-1.28.0.tar.gz'),
       ('jq-1.8.1','lr442/inputs/jq-1.8.1.tar.gz')]
written=[]
for name,f in cases:
    arc=root.parent/f
    with tarfile.open(arc) as tar:
        eligible=sorted((x for x in tar if x.isfile() and x.name.endswith(('.c','.h','.md','.adoc'))),key=lambda x:x.name)
        body=bytearray()
        for m in eligible:
            if len(body)>=262144:break
            with tar.extractfile(m) as v:body.extend(v.read(262144-len(body)))
        assert len(body)>=131072,name
        (root/'corpus'/f'{name}.txt').write_bytes(body)
        written.append((name,sha256(arc.read_bytes()).hexdigest(),sha256(body).hexdigest(),len(body)))
    if name.startswith('curl'):
        data=arc.read_bytes()[7000:7000+262144]
        (root/'corpus'/'compressed-control.txt').write_bytes(data)
        written.append(('compressed-control',sha256(arc.read_bytes()).hexdigest(),sha256(data).hexdigest(),len(data)))
(root/'raw'/'corpus.txt').write_text('name archive_sha256 fixture_sha256 bytes\n'+''.join(f'{n} {a} {b} {size}\n' for n,a,b,size in written))
