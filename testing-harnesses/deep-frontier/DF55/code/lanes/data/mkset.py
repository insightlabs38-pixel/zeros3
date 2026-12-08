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
    elif name == "holdout":
        # F23 HOLDOUT.md (frozen before this set was first built): families not
        # used in development. Shared libraries (authentic executables and data),
        # Perl 5.38.2 library tars (authentic source), new-seed incompressible.
        lib = "/usr/lib/x86_64-linux-gnu"
        for fn in ("libavcodec.so.60.31.102", "libx265.so.199", "libicudata.so.74.2", "libasan.so.8.0.0"):
            emit(out, "lib/" + fn, open(os.path.join(lib, fn), "rb").read(), man)
        perl = "/usr/share/perl/5.38.2"
        emit(out, "perl/unicore.tar", tar_dir(os.path.join(perl, "unicore"), "/usr/share/perl"), man)
        buf = io.BytesIO()  # the rest of the library, unicore excluded
        with tarfile.open(fileobj=buf, mode="w", format=tarfile.USTAR_FORMAT) as t:
            for dp, dns, fns in sorted(os.walk(perl)):
                dns[:] = sorted(d for d in dns if not (dp == perl and d == "unicore"))
                for fn in sorted(fns):
                    p = os.path.join(dp, fn)
                    if not os.path.isfile(p) or os.path.islink(p):
                        continue
                    ti = t.gettarinfo(p, arcname=os.path.relpath(p, "/usr/share/perl"))
                    ti.mtime, ti.uid, ti.gid, ti.uname, ti.gname = 0, 0, 0, "", ""
                    with open(p, "rb") as f:
                        t.addfile(ti, f)
        emit(out, "perl/lib.tar", buf.getvalue(), man)
        rng = random.Random(2399)
        for i in range(2):
            emit(out, "rand/h%d" % i, rng.randbytes(6 << 20), man)
    elif name == "h55":
        # DF55 holdout (rule frozen in DF55/LEDGER.md before this set was first built): the three largest
        # regular lib*.so.* files of /usr/lib/x86_64-linux-gnu not used by F23, USTAR tars of five Python 3.13
        # stdlib packages, two 6 MiB incompressible objects of a new seed.
        lib = "/usr/lib/x86_64-linux-gnu"
        used = {"libavcodec.so.60.31.102", "libx265.so.199", "libicudata.so.74.2", "libasan.so.8.0.0"}
        cands = []
        for fn in os.listdir(lib):
            p = os.path.join(lib, fn)
            if fn.startswith("lib") and ".so." in fn and fn not in used and os.path.isfile(p) and not os.path.islink(p):
                cands.append((os.path.getsize(p), fn))
        for _, fn in sorted(cands, reverse=True)[:3]:
            emit(out, "lib/" + fn, open(os.path.join(lib, fn), "rb").read(), man)
        base = "/usr/lib/python3.13"
        for d in ("asyncio", "concurrent", "logging", "importlib", "unittest"):
            emit(out, "py313/" + d + ".tar", tar_dir(os.path.join(base, d), base), man)
        rng = random.Random(5501)
        for i in range(2):
            emit(out, "rand/q%d" % i, rng.randbytes(6 << 20), man)
    elif name == "h55b":
        # DF55 fresh confirmation of revision D55-D2 (rule frozen in DF55/LEDGER.md before this set was first
        # built): ranks 4-6 by size of the same library rule as h55, USTAR tars of five other Python 3.13
        # stdlib packages, two 6 MiB incompressible objects of seed 5502.
        lib = "/usr/lib/x86_64-linux-gnu"
        used = {"libavcodec.so.60.31.102", "libx265.so.199", "libicudata.so.74.2", "libasan.so.8.0.0"}
        cands = []
        for fn in os.listdir(lib):
            p = os.path.join(lib, fn)
            if fn.startswith("lib") and ".so." in fn and fn not in used and os.path.isfile(p) and not os.path.islink(p):
                cands.append((os.path.getsize(p), fn))
        for _, fn in sorted(cands, reverse=True)[3:6]:
            emit(out, "lib/" + fn, open(os.path.join(lib, fn), "rb").read(), man)
        base = "/usr/lib/python3.13"
        for d in ("email", "json", "http", "urllib", "xml"):
            emit(out, "py313/" + d + ".tar", tar_dir(os.path.join(base, d), base), man)
        rng = random.Random(5502)
        for i in range(2):
            emit(out, "rand/b%d" % i, rng.randbytes(6 << 20), man)
    else:
        sys.exit("unknown set " + name)
    with open(os.path.join(out, "manifest.jsonl"), "w") as f:
        for m in man:
            f.write(json.dumps(m) + "\n")
    tot = sum(m["size"] for m in man)
    print(name, len(man), "objects", tot, "bytes")

main()
