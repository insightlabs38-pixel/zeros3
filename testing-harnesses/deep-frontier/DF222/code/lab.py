#!/usr/bin/env python3
"""DF222 lab: package sets against a plain mirror directory, per-job cache copies and hard-linked snapshots.

Inputs from code/fetch.sh in $LAB (/tmp/lab2): three releases of a Go program's module closure (GOMODCACHE as `go get` and
`go mod tidy` leave it) and two of a Python job's wheels, each with its lock (go.sum, requirements with --hash).
Everything below runs offline; consumers (go, pip) have proxies that refuse every connection.
Writes one JSON object per line to stdout. Usage: Z=/path/to/zeros3 python3 -I lab.py [ROUNDS]
"""
import json, os, re, resource, shutil, signal, subprocess, sys, time, uuid

Z = os.environ["Z"]
L = os.environ.get("LAB", "/tmp/lab2")
W = os.environ.get("WORK", "/tmp/lab2w")
ROUNDS = int(sys.argv[1]) if len(sys.argv) > 1 else 3
OFF = {"HTTPS_PROXY": "http://127.0.0.1:9", "HTTP_PROXY": "http://127.0.0.1:9", "NO_PROXY": "127.0.0.1", "GOSUMDB": "off",
       "GOTOOLCHAIN": "local", "GOFLAGS": "-modcacherw", "GOWORK": "off", "PIP_NO_CACHE_DIR": "1", "PIP_DISABLE_PIP_VERSION_CHECK": "1"}
GENS = [{"go": f"{L}/mc{g}/cache/download", "gosum": f"{L}/app{g}/go.sum", "app": f"{L}/app{g}",
         "wh": f"{L}/py{g}/wh" if g < 3 else None, "req": f"{L}/py{min(g, 2)}/req.txt"} for g in (1, 2, 3)]


def emit(**kw):
    print(json.dumps(kw), flush=True)


def run(cmd, env=None, cwd=None, check=True):
    e = dict(os.environ)
    e.update(env or {})
    r0 = resource.getrusage(resource.RUSAGE_CHILDREN)
    t0 = time.perf_counter()
    p = subprocess.run(cmd, env=e, cwd=cwd, capture_output=True, text=True)
    wall = time.perf_counter() - t0
    r1 = resource.getrusage(resource.RUSAGE_CHILDREN)
    if check and p.returncode != 0:
        raise SystemExit(f"{cmd}: {p.returncode}\n{p.stdout[-2000:]}\n{p.stderr[-2000:]}")
    return p, wall, (r1.ru_utime - r0.ru_utime) + (r1.ru_stime - r0.ru_stime)


def du(path):  # apparent bytes and allocated bytes, hard links once
    a = int(subprocess.run(["du", "-sb", path], capture_output=True, text=True).stdout.split()[0])
    k = int(subprocess.run(["du", "-sk", path], capture_output=True, text=True).stdout.split()[0])
    return a, k * 1024


def zjson(p):
    return json.loads(p.stdout)


def gobuild(proxy, tag):  # a cold module cache, the app of the generation
    mc = f"{W}/mc-{uuid.uuid4().hex[:8]}"
    p, wall, cpu = run(["go", "build", "-o", "/dev/null", "."], env={**OFF, "GOPROXY": proxy, "GOMODCACHE": mc}, cwd=tag)
    shutil.rmtree(mc, ignore_errors=True)
    return wall


def pipinstall(args):
    t = f"{W}/pyt-{uuid.uuid4().hex[:8]}"
    p, wall, cpu = run(["python3", "-m", "pip", "install", "-q", "--require-hashes", "--target", t, "--python-version", "3.13", "--only-binary=:all:",
                        "--platform", "manylinux2014_x86_64"] + args, env=OFF)
    shutil.rmtree(t, ignore_errors=True)
    return wall


def main():
    shutil.rmtree(W, ignore_errors=True)
    os.makedirs(W)
    st, dst = f"{W}/st", f"{W}/dst"
    run([Z, "tree", "create", "-store", st])
    run([Z, "tree", "create", "-store", dst])
    st2 = f"{W}/st2"
    STAGE_GO = zjson(run([Z, "tree", "create", "-store", st2])[0])["tree"]
    STAGE_PY = zjson(run([Z, "tree", "create", "-store", st2])[0])["tree"]
    SET = str(uuid.uuid4())
    mirror, links, copies = f"{W}/mirror", f"{W}/links", f"{W}/copies"
    os.makedirs(mirror + "/go")
    os.makedirs(mirror + "/py")
    os.makedirs(links)
    for g, x in enumerate(GENS, 1):
        # The set: the job's closure only, every earlier one kept with its lock.
        cmd = [Z, "packages", "build", "-store", st, "-only-locked", "-lock", f"go{g}={x['gosum']}"]
        srcs = [f"dir:{x['go']}"]
        if x["wh"]:
            cmd += ["-lock", f"py{g}={x['req']}"]
            srcs.append(f"dir:{x['wh']}")
        p, wall, cpu = run(cmd + [SET] + srcs)
        b = zjson(p)
        built_root = b["root"]
        emit(arm="set", step="build", gen=g, wall=round(wall, 3), cpu=round(cpu, 3), **{k: b[k] for k in ("members", "files", "bytes", "files_read", "bytes_read", "files_taken", "bytes_taken", "files_skipped", "files_ignored", "bytes_written")})
        a, k = du(st)
        emit(arm="set", step="retained", gen=g, apparent=a, allocated=k)
        # The same through trees, as a server gets it: the directories synced (only what changed is stored), then built by reference.
        t0 = time.perf_counter()
        run([Z, "tree", "sync", "-store", st2, x["go"], STAGE_GO])
        tw = time.perf_counter() - t0
        cmd = [Z, "packages", "build", "-store", st2, "-only-locked", "-lock", f"go{g}={x['gosum']}"]
        srcs = [f"tree:{STAGE_GO}"]
        if x["wh"]:
            run([Z, "tree", "sync", "-store", st2, x["wh"], STAGE_PY])
            cmd += ["-lock", f"py{g}={x['req']}"]
            srcs.append(f"tree:{STAGE_PY}")
        p, wall, cpu = run(cmd + [SET] + srcs)
        b = zjson(p)
        emit(arm="set-tree", step="build", gen=g, sync_wall=round(tw, 3), wall=round(wall, 3), cpu=round(cpu, 3), root_equal=b["root"] == built_root,
             **{k: b[k] for k in ("files_read", "bytes_read", "files_same_unread", "files_taken")})
        # A plain mirror: what the jobs' tools fetched, put together (as Athens or a shared GOMODCACHE keeps it).
        t0 = time.perf_counter()
        subprocess.run(["cp", "-r", "--update=none", x["go"] + "/.", mirror + "/go/"], check=True)
        if x["wh"]:
            subprocess.run(["cp", "-r", "--update=none", x["wh"] + "/.", mirror + "/py/"], check=True)
        a, k = du(mirror)
        emit(arm="mirror", step="retained", gen=g, apparent=a, allocated=k, wall=round(time.perf_counter() - t0, 3))
        # Snapshots of the mirror by hard links (rsync --link-dest), and a copy per job (a CI cache).
        prev = ["--link-dest", f"{links}/g{g-1}"] if g > 1 else []
        subprocess.run(["rsync", "-a"] + prev + [mirror + "/", f"{links}/g{g}/"], check=True)
        a, k = du(links)
        emit(arm="links", step="retained", gen=g, apparent=a, allocated=k)
        os.makedirs(f"{copies}/g{g}")
        subprocess.run(["cp", "-r", x["go"], f"{copies}/g{g}/go"], check=True)
        if x["wh"]:
            subprocess.run(["cp", "-r", x["wh"], f"{copies}/g{g}/py"], check=True)
        a, k = du(copies)
        emit(arm="copies", step="retained", gen=g, apparent=a, allocated=k)
        # To another host that has the previous generation: the set as a bundle of what it lacks; the mirror by rsync.
        bf = f"{W}/g{g}.bundle"
        base = ["-base", str(g - 1)] if g > 1 else []
        p, wall, cpu = run([Z, "tree", "bundle-export", "-store", st] + base + ["-out", bf, SET])
        size = os.path.getsize(bf)
        p, wall2, cpu2 = run([Z, "tree", "bundle-import", "-store", dst, bf])
        emit(arm="set", step="transfer", gen=g, bytes=size, export_wall=round(wall, 3), import_wall=round(wall2, 3))
        os.remove(bf)
        p = subprocess.run(["rsync", "-a", "--stats", mirror + "/", f"{W}/rsync-dst/"], capture_output=True, text=True, check=True)
        sent = int(re.search(r"Total bytes sent: ([\d,]+)", p.stdout).group(1).replace(",", ""))
        emit(arm="mirror", step="transfer", gen=g, bytes=sent)
    p, wall, cpu = run([Z, "packages", "verify", "-store", dst, SET])
    emit(arm="set", step="verify_at_destination", wall=round(wall, 3), cpu=round(cpu, 3), ok=zjson(p)["ok"])
    # Time to a usable directory and to a build, generation 3's job; Python's of generation 2. Interleaved rounds.
    x3, x2 = GENS[2], GENS[1]
    for r in range(ROUNDS):
        for arm in ("export", "mirror", "serve", "export-py", "mirror-py", "serve-py"):
            out = f"{W}/out-{uuid.uuid4().hex[:8]}"
            if arm == "export":
                p, wall, cpu = run([Z, "packages", "export", "-store", st, "-lock", "go3", "-out", out, SET])
                a, _ = du(out)
                b = gobuild(f"file://{out}/go", x3["app"])
                emit(arm="set", step="usable", round=r, export_wall=round(wall, 3), export_bytes=a, build_wall=round(b, 3))
            elif arm == "mirror":
                t0 = time.perf_counter()
                subprocess.run(["cp", "-r", mirror, out], check=True)
                wall = time.perf_counter() - t0
                a, _ = du(out)
                b = gobuild(f"file://{out}/go", x3["app"])
                emit(arm="mirror", step="usable", round=r, export_wall=round(wall, 3), export_bytes=a, build_wall=round(b, 3))
            elif arm == "serve":
                t0 = time.perf_counter()
                srv = subprocess.Popen([Z, "packages", "serve", "-store", st, "-lock", "go3", "-addr", "127.0.0.1:8099", SET], stderr=subprocess.PIPE, text=True)
                srv.stderr.readline()  # listening
                ready = time.perf_counter() - t0
                b = gobuild("http://127.0.0.1:8099/go", x3["app"])
                srv.send_signal(signal.SIGTERM)
                srv.wait()
                emit(arm="set", step="serve", round=r, ready_wall=round(ready, 3), build_wall=round(b, 3))
            elif arm == "export-py":
                p, wall, cpu = run([Z, "packages", "export", "-store", st, "-lock", "py2", "-out", out, SET])
                b = pipinstall(["-r", x2["req"], "--index-url", f"file://{out}/pypi/simple"])
                emit(arm="set", step="usable_py", round=r, export_wall=round(wall, 3), install_wall=round(b, 3))
            elif arm == "mirror-py":
                b = pipinstall(["-r", x2["req"], "--no-index", "--find-links", mirror + "/py"])
                emit(arm="mirror", step="usable_py", round=r, install_wall=round(b, 3))
            elif arm == "serve-py":
                srv = subprocess.Popen([Z, "packages", "serve", "-store", st, "-lock", "py2", "-addr", "127.0.0.1:8098", SET], stderr=subprocess.PIPE, text=True)
                srv.stderr.readline()
                b = pipinstall(["-r", x2["req"], "--index-url", "http://127.0.0.1:8098/simple/"])
                srv.send_signal(signal.SIGTERM)
                srv.wait()
                emit(arm="set", step="serve_py", round=r, install_wall=round(b, 3))
            shutil.rmtree(out, ignore_errors=True)
    # An unchanged rebuild of generation 3 from the same directory: everything is read for its digest, nothing is taken.
    p, wall, cpu = run([Z, "packages", "build", "-store", st, "-only-locked", "-lock", f"go3={x3['gosum']}", SET, f"dir:{x3['go']}"])
    b = zjson(p)
    emit(arm="set", step="rebuild_same", wall=round(wall, 3), cpu=round(cpu, 3), status=b["status"], files_read=b["files_read"], files_same=b["files_same"])
    p, wall, cpu = run([Z, "repack", "-store", st, "-apply"])
    a, k = du(st)
    emit(arm="set", step="retained_after_repack", apparent=a, allocated=k, wall=round(wall, 3))


if __name__ == "__main__":
    main()
