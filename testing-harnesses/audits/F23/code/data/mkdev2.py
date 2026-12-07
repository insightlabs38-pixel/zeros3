# mkdev2.py DEVDIR OUTDIR: the dev set after a mutation (two keys replaced by
# their Go 1.27.0 counterparts, one key added): OUTDIR/delta.jsonl holds the
# changed objects, OUTDIR/manifest.jsonl the whole expected destination.
import hashlib, json, os, sys
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
dev, out = sys.argv[1], sys.argv[2]
os.makedirs(os.path.join(out, "files"), exist_ok=True)
G127 = "/root/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.0.linux-amd64"
G124 = "/usr/local/go1.24.7"
import importlib.util
spec = importlib.util.spec_from_file_location("mkset", os.path.join(os.path.dirname(os.path.abspath(__file__)), "mkset.py"))
man = {json.loads(l)["key"]: json.loads(l) for l in open(os.path.join(dev, "manifest.jsonl"))}
def entry(key, data):
    p = os.path.join(out, "files", key.replace("/", "__"))
    open(p, "wb").write(data)
    return {"key": key, "sha": hashlib.sha256(data).hexdigest(), "size": len(data), "file": p}
import tarfile, io
def tar_dir(path, root):
    buf = io.BytesIO()
    with tarfile.open(fileobj=buf, mode="w", format=tarfile.USTAR_FORMAT) as t:
        for dp, dns, fns in sorted(os.walk(path)):
            dns.sort()
            for fn in sorted(fns):
                q = os.path.join(dp, fn)
                if not os.path.isfile(q) or os.path.islink(q):
                    continue
                ti = t.gettarinfo(q, arcname=os.path.relpath(q, root))
                ti.mtime, ti.uid, ti.gid, ti.uname, ti.gname = 0, 0, 0, "", ""
                with open(q, "rb") as f:
                    t.addfile(ti, f)
    return buf.getvalue()
delta = [entry("bin/link", open(os.path.join(G127, "pkg/tool/linux_amd64/link"), "rb").read()),
         entry("src/cmd-compile-internal-ssa.tar", tar_dir(os.path.join(G127, "src/cmd/compile/internal/ssa"), G127)),
         entry("bin/vet127", open(os.path.join(G127, "pkg/tool/linux_amd64/vet"), "rb").read())]
for d in delta:
    man[d["key"]] = d
with open(os.path.join(out, "delta.jsonl"), "w") as f:
    for d in delta: f.write(json.dumps(d) + "\n")
with open(os.path.join(out, "manifest.jsonl"), "w") as f:
    for k in sorted(man): f.write(json.dumps(man[k]) + "\n")
print("delta", [(d["key"], d["size"]) for d in delta], "total objects", len(man))
