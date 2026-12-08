from pathlib import Path
import sys
from sys import argv
s=Path(argv[1]).read_text().replace('import fcntl,json,os,sys,tempfile,subprocess','import fcntl,json,os,sys,tempfile,subprocess,struct,re')
a=s.index('def check(root,mode):')
b=s.index('def reader(root,case):',a)
s=s[:a]+'''ENTRY=struct.Struct("<33sIQI")
HEAD=struct.Struct("<4sI")
def encode(rows):
 result=bytearray(HEAD.pack(b"IX50",len(rows)))
 for k,f,off,n,_ in rows:
    mm=re.fullmatch(r"p(\\d+)\\.(old|new)",f)
    if mm is None:raise ValueError("noncanonical extent name")
    tag=2*int(mm[1])+int(mm[2]=="new")
    result+=ENTRY.pack(k[0].encode()+bytes.fromhex(k[1:]),tag,off,n)
 return bytes(result)

def decode(b,digest):
 if sha256(b).hexdigest()!=digest or len(b)<HEAD.size:
    raise ValueError("bad published index digest")
 magic,n=HEAD.unpack_from(b)
 if magic!=b"IX50" or len(b)!=HEAD.size+n*ENTRY.size:
    raise ValueError("bad published index shape")
 for i in range(n):
    raw,tag,off,ln=ENTRY.unpack_from(b,HEAD.size+i*ENTRY.size)
    old="new" if tag%2 else "old"
    yield raw[:1].decode()+raw[1:].hex(),f"p{tag//2}.{old}",off,ln

def head(gen,idx):
 return (gen+" "+sha256(idx).hexdigest()).encode()

def check(root,mode,digest):
 raw=(root/(mode+".index")).read_bytes()
 rows=list(decode(raw,digest))
 want=json.loads((root/(mode+".truth")).read_text())
 if {x[0] for x in rows}!=set(want) or len(rows)!=len(want):
    raise ValueError("index live set differs")
 for key,f,off,n in rows:
    p=root/f
    if off+n>p.stat().st_size:raise ValueError("published extent out of bounds")
    with p.open("rb") as fd:
        fd.seek(off)
        if sha256(fd.read(n)).hexdigest()!=want[key]:raise ValueError("readback differs")
 return len(rows)
'''+s[b:]
pairs=[
 ('gen=(root/"HEAD").read_text()','state=(root/"HEAD").read_text(); gen,digest=state.split()'),
 ('if (root/"HEAD").read_text()!=gen:', 'if (root/"HEAD").read_text()!=state:'),
 ('check(root,gen)','check(root,gen,digest)'),
 ('for tag,b in [\n      ("HEAD",b"old"),("old.index",json.dumps(before).encode()),','before_index=encode(before)\n    for tag,b in [\n      ("HEAD",head("old",before_index)),("old.index",before_index),'),
 ('for tag,b in [("new.index",json.dumps(after).encode()),','after_index=encode(after)\n        # A changed index must not satisfy either published digest.\n        try:list(decode(after_index[:-1],sha256(after_index).hexdigest()))\n        except ValueError:pass\n        else:raise ValueError("truncated index accepted")\n        for tag,b in [("new.index",after_index),'),
 ('write(root/"HEAD.next",b"new");','newhead=head("new",after_index);write(root/"HEAD.next",newhead);'),
 ('reported_data=sum((root/n).stat().st_blocks*512 for n in {r[1] for r in after})','''reported_data=sum((root/n).stat().st_blocks*512 for n in {r[1] for r in after})
        metadata=sum((root/n).stat().st_blocks*512 for n in ("new.index","HEAD"))
        native=sum(f.stat().st_blocks*512 for f in (family/"before").iterdir() if f.name in needed)'''),
 ('retained_data_blocks={reported_data} stale_retry=', 'retained_data_blocks={reported_data} indexed={reported_data+metadata} native={native} metadata_blocks={metadata} publication_bytes={len(newhead)+len(after_index)} stale_retry='),
]
for a,b in pairs:
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
Path(sys.argv[2]).write_text(s)
