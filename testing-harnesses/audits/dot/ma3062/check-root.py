from pathlib import Path
import hashlib,sys
wk=Path(sys.argv[1]);man=Path(sys.argv[2])
d={p:s for s,p in (l.split() for l in man.read_text().splitlines())}
if {p.name for p in wk.glob("*.go")}|{"go.mod"}!=d.keys():
    raise SystemExit("root file roster different")
def git(v):return hashlib.sha1(f"blob {len(v)}\0".encode()+v).hexdigest()
for k,h in d.items():
    if git((wk/k).read_bytes())!=h:raise SystemExit("unexpected root file "+k)
print("exact upstream root source inputs:",len(d))
