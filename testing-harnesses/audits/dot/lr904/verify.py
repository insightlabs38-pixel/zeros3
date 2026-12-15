"""Restore missing large fixtures without repeating completed native tests."""
from pathlib import Path
import hashlib,json,subprocess,sys,tempfile

d=Path(__file__).resolve().parent
receipt=d/"raw/input-receipt.jsonl"
rows=[json.loads(line) for line in receipt.read_text().splitlines()]
assert sorted(x["type"] for x in rows)==["ext4","squashfs"]
inputs=[(d/"tmp"/f'{row["type"]}.{ext}',row[label+"_sha256"],row[label+"_b"])
        for row in rows for ext,label in (("gz","compressed"),("raw","raw"))]

def exact(path,want,n):
    if not path.is_file() or path.stat().st_size!=n:
        return False
    with path.open("rb") as f:
        return hashlib.file_digest(f,"sha256").hexdigest()==want

if any(not exact(*row) for row in inputs):
    for path,want,n in inputs:
        if path.suffix==".gz" and path.is_file() and not exact(path,want,n):
            with tempfile.NamedTemporaryFile(prefix="stale-image.",dir=path.parent,delete=False) as f:
                backup=Path(f.name)
            path.replace(backup)
    subprocess.run([sys.executable,str(d/"fill.py")],check=True,stdout=subprocess.DEVNULL)
    assert all(exact(*row) for row in inputs), "restored image differs from pinned receipt"
print("Four pinned image fixtures hash-verified")
