"""Extension of LR1002 over authentic Apache donated/scrubbed footer inputs only."""
from hashlib import sha1
import importlib.util
import json
from pathlib import Path
import tempfile

p=Path(__file__).resolve().parent
spec=importlib.util.spec_from_file_location("lr1002",p.parent/'lr1002'/'experiment.py')
mod=importlib.util.module_from_spec(spec);spec.loader.exec_module(mod)
out=[]
with tempfile.TemporaryDirectory(dir=p) as tmp:
    for item in json.loads((p/'manifest.json').read_text())['rows']:
        b=(p/'data'/item['name']).read_bytes()
        assert len(b)==item['size'] and sha1(f'blob {len(b)}\0'.encode()+b).hexdigest()==item['blob']
        assert b[-4:]==b'PAR1' and int.from_bytes(b[-8:-4],'little')==len(b)-8
        for mode in ('whole','inline8','start-8192','end-8192','start-16384','end-16384','start-65536','end-65536'):
            out.append(mod.run(b,item['name'],mode,Path(tmp)))
assert len(out)==32
for row in out: print(json.dumps(row,separators=(',',':')))
