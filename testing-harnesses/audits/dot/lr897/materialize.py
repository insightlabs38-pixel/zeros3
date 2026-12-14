from pathlib import Path
import hashlib
import json
import subprocess

here=Path(__file__).resolve().parent
tile_dir=here.parent/"lr896/tmp/tiles"
materialized=here/"tmp/fixture"
tile_dir.mkdir(parents=True,exist_ok=True)
materialized.mkdir(parents=True,exist_ok=True)
rows=json.loads((here.parent/"lr896/raw/sumdb.jsonl").read_text().splitlines()[0])["tiles"]
if len(rows)!=36:
    raise SystemExit("expected 36 pinned public tiles")
known={}
def h(data):return hashlib.sha256(data).hexdigest()
for row in rows:
    t,w=row["tile"],row["width"]
    url=f"https://sum.golang.org/tile/8/data/{t:03d}"+(f".p/{w}" if w!=256 else "")
    assert url==row["url"]
    p=tile_dir/f"{t:03d}-{w:03d}.txt"
    if not p.exists():
        p.write_bytes(subprocess.check_output(["curl","-fsSL","--connect-timeout","10","--max-time","30",url]))
    data=p.read_bytes()
    if len(data)!=row["bytes"] or h(data)!=row["sha256"]:
        raise SystemExit(f"pinned tile changed: {t}/{w}")
    known[t,w]=data
out=[]
for start in (0,120,810):
    head=b"".join(known[start+i,256] for i in range(6))
    labels=[]
    for width in (48,96,144,192,240,256):
        part=known[start+6,width]
        assert known[start+6,256].startswith(part)
        body=head+part
        n=f"{start:03d}-{width:03d}.raw"
        p=materialized/n
        if p.exists() and p.read_bytes()!=body:
            raise SystemExit(f"body changed: {n}")
        if not p.exists():
            p.write_bytes(body)
        labels.append(dict(file=n,sha=h(body),size=len(body)))
    out.append(labels)
(materialized/"bodies.json").write_text(json.dumps(out,sort_keys=True)+"\n")
print("Verified 36 provider tiles and 18 unique proof bodies.")
