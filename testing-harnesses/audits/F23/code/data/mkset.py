# mkset.py SET OUTDIR: build a bounded object set from local authentic files
# (or a seeded synthetic generator) and write OUTDIR/manifest.jsonl with
# {key, sha, size, file}. Nothing is downloaded. Deterministic.
import hashlib, json, os, random, sys, tarfile, io

def tar_dir(path, root):
    buf = io.BytesIO()
    with tarfile.open(fileobj=buf, mode="w", format=tarfile.USTAR_FORMAT) as t:
        for dp, dns, fns in sorted(os.walk(path)):
            dns.sort()
            for fn in sorted(fns):
                p = os.path.join(dp, fn)
                if not os.path.isfile(p) or os.path.islink(p):
                    continue
                ti = t.gettarinfo(p, arcname=os.path.relpath(p, root))
                ti.mtime, ti.uid, ti.gid, ti.uname, ti.gname = 0, 0, 0, "", ""
                with open(p, "rb") as f:
                    t.addfile(ti, f)
    return buf.getvalue()

def emit(out, key, data, man):
    p = os.path.join(out, "files", key.replace("/", "__"))
    os.makedirs(os.path.dirname(p), exist_ok=True)
    with open(p, "wb") as f:
        f.write(data)
    man.append({"key": key, "sha": hashlib.sha256(data).hexdigest(), "size": len(data), "file": p})

def main():
    name, out = sys.argv[1], sys.argv[2]
    os.makedirs(out, exist_ok=True)
    man = []
    G124 = "/usr/local/go1.24.7"
    G127 = "/root/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.0.linux-amd64"
    if name == "dev":
        # Go 1.24.7 tool binaries (authentic executables), tars of Go 1.24.7
        # src/cmd subdirectories (authentic source), synthetic incompressible.
        tools = os.path.join(G124, "pkg/tool/linux_amd64")
        for fn in sorted(os.listdir(tools)):
            if fn in ("compile", "link", "vet", "cgo", "asm", "trace"):
                emit(out, "bin/" + fn, open(os.path.join(tools, fn), "rb").read(), man)
        for d in ("compile/internal/ssa", "go/internal/load", "link/internal/ld", "internal/obj", "vendor/golang.org/x/tools"):
            emit(out, "src/cmd-" + d.replace("/", "-") + ".tar", tar_dir(os.path.join(G124, "src/cmd", d), G124), man)
        rng = random.Random(2301)
        for i in range(4):
            emit(out, "rand/r%d" % i, rng.randbytes(6 << 20), man)
    elif name == "small":
        # many small authentic files (Python 3.12 stdlib email/json/http), bundled on offload
        base = "/usr/lib/python3.12"
        for d in ("email", "json", "http", "urllib", "xml"):
            for dp, dns, fns in sorted(os.walk(os.path.join(base, d))):
                dns[:] = sorted(x for x in dns if x != "__pycache__")
                for fn in sorted(fns):
                    if fn.endswith(".py"):
                        p = os.path.join(dp, fn)
                        emit(out, "py312/" + os.path.relpath(p, base), open(p, "rb").read(), man)
    else:
        sys.exit("unknown set " + name)
    with open(os.path.join(out, "manifest.jsonl"), "w") as f:
        for m in man:
            f.write(json.dumps(m) + "\n")
    tot = sum(m["size"] for m in man)
    print(name, len(man), "objects", tot, "bytes")

main()
