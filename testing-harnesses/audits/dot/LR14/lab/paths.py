from pathlib import Path
import tarfile,sys,hashlib
file,out=sys.argv[1:]
with tarfile.open(file,'r:gz') as t:
    names={m.name.split('/',1)[1] for m in t if m.isfile() and '/' in m.name and '\n' not in m.name}
keys=sorted(names,key=lambda k:hashlib.sha256(('lr14/path/v1/'+k).encode()).digest())
assert len(keys)>4096
Path(out).write_text('\n'.join(keys)+'\n')
