from pathlib import Path
import hashlib
import json
import subprocess

p=Path(__file__).resolve().parent
for e in json.loads((p/'fixtures.json').read_text()):
    dest=p/'data'/f"{e['name']}.safetensors"
    dest.parent.mkdir(exist_ok=True)
    tmp=dest.with_suffix('.staged')
    def verify(path):
        return path.exists() and path.stat().st_size==e['size'] and hashlib.sha256(path.read_bytes()).hexdigest()==e['sha256']
    if not verify(dest):
        subprocess.run(['curl','-fLsS','--retry','2','--max-time','90','--max-filesize',str(e['size']),e['url'],'-o',str(tmp)],check=True)
        if not verify(tmp):
            raise SystemExit("source bytes do not match pinned LFS metadata")
        tmp.replace(dest)
