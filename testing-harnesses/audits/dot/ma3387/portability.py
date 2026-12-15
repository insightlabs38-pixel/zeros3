"""Compare unstamped byte-level transformations, not line numbers."""
from pathlib import Path
from tempfile import TemporaryDirectory
from hashlib import sha256
import subprocess,re
root=Path(__file__).resolve().parents[1]
old,new=[root/x/'upstream'/'zeros3.go' for x in ('ma3335','ma3382')]
ids=('cb73ae26516bdb211defa9fbf6a6aaee7f7b907b','379e2843c58b26c3a97af3799f458a923bb302ab')
assert [subprocess.check_output(['git','hash-object',str(x)],text=True).strip() for x in (old,new)]==list(ids)
for i in (3359,3371,3375,3378,3380,3381):
    name=f'ma{i}'
    changed=[]
    with TemporaryDirectory() as tmp:
        for j,src in enumerate((old,new)):
            out=Path(tmp)/f'{j}.go'
            r=subprocess.run(['python3',str(root/name/'generate.py'),str(src),str(out)],capture_output=True)
            if r.returncode:
                print(name,'owner',j,'anchor did not apply')
                break
            d=subprocess.run(['diff','-U0',str(src),str(out)],capture_output=True)
            assert d.returncode==1,(name,d.returncode)
            rows=[]
            for line in d.stdout.splitlines()[2:]:
                if line.startswith(b'@@'):rows.append(b'@@')
                else:
                    assert line[:1] in (b'-',b'+'), (name,line)
                    rows.append(line)
            changed.append(b'\n'.join(rows))
    if len(changed)==2:
        print(name, 'identical edit hunks' if changed[0]==changed[1] else 'different edit hunks',
              len(changed[0]),sha256(changed[0]).hexdigest(),sha256(changed[1]).hexdigest())
