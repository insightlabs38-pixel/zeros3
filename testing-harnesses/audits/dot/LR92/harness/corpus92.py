#!/usr/bin/env python3
"""Freeze bounded real files and fully scripted derivatives; no input is uploaded."""
import gzip, hashlib, pathlib, sqlite3, sys
from PIL import Image, __version__ as pillow
logs,go,repo,out=map(pathlib.Path,sys.argv[1:5])
out.mkdir(parents=True,exist_ok=True)
rows=[]
def add(split,family,name,data):
    f=out/(name+'.bin'); f.write_bytes(data)
    rows.append((split,family,name,len(data),hashlib.sha256(data).hexdigest()))
def bounded_file(path):
    size=path.stat().st_size
    with path.open('rb') as f:
        if size>3*(1<<20):f.seek((size//3)&~4095)
        return f.read(1<<20)
for split,names in (('dev',('OpenStack','Linux')),('held',('Apache','OpenSSH','HDFS','Hadoop'))):
    for n in names:
        data=(logs/(n+'_2k.log')).read_bytes()
        add(split,'log',n,data)
        if n in ('Linux','Apache','HDFS'):
            add(split,'compressed',n+'-gzip',gzip.compress(data,compresslevel=5,mtime=0))
    db=out/(split+'.sqlite')
    if db.exists():db.unlink()
    c=sqlite3.connect(db)
    c.execute('pragma page_size=4096')
    c.execute('pragma journal_mode=off')
    c.execute('create table logs (source text, number integer, payload blob, primary key(source,number)) without rowid')
    for n in names:
        data=(logs/(n+'_2k.log')).read_bytes()
        c.executemany('insert into logs values(?,?,?)', ((n,i,a) for i,a in enumerate(data.splitlines())))
    c.commit()
    c.execute('vacuum');c.close()
    add(split,'database',split+'-sqlite',db.read_bytes());db.unlink()
add('dev','executable','gofmt',bounded_file(go/'bin/gofmt'))
add('dev','source','zeros3-source',bounded_file(repo))
for n in ('git','openssl'):
    f=pathlib.Path('/usr/bin')/n
    assert f.open('rb').read(4)==b'\x7fELF',f
    add('held','executable',n+'-elf',bounded_file(f))
add('held','executable','go-exec',bounded_file(go/'bin/go'))
for sub, name in (('png/testdata','benchRGB.png'),('testdata','video-001.jpeg'),('testdata','video-005.gray.jpeg')):
    f=go/'src/image'/sub/name
    add('held','images-rgb',name+'-pixels',Image.open(f).convert('RGB').tobytes())
    add('held','compressed',name+'-original',f.read_bytes())
print('split\tfamily\tname\tbytes\tsha256')
for r in sorted(rows):print(*r,sep='\t')
print(f'# image decoder Pillow {pillow}; database SQLite {sqlite3.sqlite_version}')
