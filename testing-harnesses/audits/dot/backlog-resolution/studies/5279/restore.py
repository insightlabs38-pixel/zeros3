from pathlib import Path
import json,hashlib,sys
out=Path('studies/5279/out');x=json.load(open(out/'scaled-fixture.json'));b=(out/x['path']).read_bytes();assert len(b)==x['bytes']and hashlib.sha256(b).hexdigest()==x['sha256'];root=Path(sys.argv[1]);root.mkdir(exist_ok=False);(root/x['path']).write_bytes(b);print(json.dumps(dict(path=x['path'],sha=x['sha256'],bytes=len(b),exact=True)))
