"""Materialize only the attested root source tree at the read-only owner."""
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
import hashlib,json,re,subprocess,tempfile
r=Path(__file__).resolve().parent.parent
here=r/"ma3306"
m=json.loads((here/"owner-root.json").read_bytes())
owner=m["commit"]
assert owner=="5e63f63e392cd29ea519ed6fa4024cfd0423af98"
assert m["tree"]=="86dc4a704d272803cee0a0f01047c47faf86df28"
assert len(m["files"])==369 and len({row["path"] for row in m["files"]})==369
dst=here/"upstream"
dst.mkdir(exist_ok=True)

def git(blob):
    return hashlib.sha1(f"blob {len(blob)}\0".encode()+blob).hexdigest()

def check(a):
    n,want,size=(a[k] for k in ("path","sha","size"))
    assert n=="go.mod" or re.fullmatch(r"zeros3[\w.]+\.go|zeros3\.go",n),n
    assert re.fullmatch(r"[0-9a-f]{40}",want) and 0<size<=6<<20
    p=dst/n
    assert not p.is_symlink()
    if p.is_file():
        b=p.read_bytes()
        if len(b)==size and git(b)==want:return "existing"
    for candidate in ("ma3259/upstream","ma3121/upstream","ma3302/src","ma3062/src"):
        f=r/candidate/n
        if f.is_file() and f.stat().st_size==size:
            b=f.read_bytes()
            if git(b)==want:
                p.write_bytes(b)
                return "reused"
    url=f"https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/{owner}/{n}"
    b=subprocess.check_output(["curl","--fail","--silent","--show-error","--retry","2","--connect-timeout","10","--max-time","35","--max-filesize",str(size),url])
    assert len(b)==size and git(b)==want,(n,git(b),len(b),want,size)
    with tempfile.NamedTemporaryFile(dir=dst,delete=False) as f:
        f.write(b)
        temp=Path(f.name)
    temp.replace(p)
    return "fetched"

with ThreadPoolExecutor(max_workers=12) as workers:
    from collections import Counter
    tally=Counter(workers.map(check,m["files"]))
assert sum(tally.values())==369
print(f"owner {owner}, tree {m['tree']}: 369 exact root blobs; {dict(tally)}")
