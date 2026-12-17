#!/usr/bin/env python3
"""DF32 lane: one optimize on a fresh copy of the ingested fixture; one JSON row.

usage: lane.py BINARY FIXTURE WORK LABEL OUT.jsonl [-- extra authority optimize args...]
Environment passes through (GOMAXPROCS, ZEROS3_*, GODEBUG). Records wall, child user/sys CPU, max RSS,
the optimizer report's phase fields, plan digest (ordered changes) and allocation with and without plan-cache/.
With DF32_READS=SUMS.json also GETs every object (reads.py). With DF32_VERIFY=1 also runs `verify -deep` and checks every object's SHA-256 through `serve` is not needed:
verify -deep re-hashes every retained version against its manifest.
"""
import hashlib, json, os, resource, subprocess, sys, time
from pathlib import Path


def alloc(root, skip=()):
    n = 0
    for dp, dns, fns in os.walk(root):
        dns[:] = [d for d in dns if not (dp == str(root) and d in skip)]
        for f in fns:
            try:
                n += os.lstat(os.path.join(dp, f)).st_blocks * 512
            except FileNotFoundError:
                pass
    return n


def run(cmd, out, err):
    r0 = resource.getrusage(resource.RUSAGE_CHILDREN)
    t0 = time.perf_counter()
    with open(out, "wb") as o, open(err, "wb") as e:
        p = subprocess.run(cmd, stdout=o, stderr=e)
    wall = time.perf_counter() - t0
    r1 = resource.getrusage(resource.RUSAGE_CHILDREN)
    return p.returncode, wall, r1.ru_utime - r0.ru_utime, r1.ru_stime - r0.ru_stime, r1.ru_maxrss


def main():
    a = sys.argv[1:]
    extra = a[a.index("--") + 1:] if "--" in a else []
    binary, fix, work, label, outp = a[:5]
    work = Path(work)
    subprocess.run(["rm", "-rf", str(work)], check=True)
    work.mkdir(parents=True)
    store = work / "store"
    subprocess.run(["cp", "-a", str(Path(fix) / "store"), str(store)], check=True)
    os.sync()
    rc, wall, u, s, rss = run([binary, "authority", "optimize", "-store", str(store)] + extra, work / "report.json", work / "stderr.txt")
    try:
        r = json.loads((work / "report.json").read_text())
    except Exception as ex:
        r = {"error": str(ex)}
    ch = r.get("changes") or []
    plan = hashlib.sha256(json.dumps(ch, sort_keys=True).encode()).hexdigest()[:16]
    row = {"label": label, "bin": hashlib.sha256(Path(binary).read_bytes()).hexdigest()[:16], "args": extra, "rc": rc,
           "env": {k: v for k, v in os.environ.items() if k.startswith(("GOMAXPROCS", "GOGC", "GOMEMLIMIT", "ZEROS3_", "DF32_"))},
           "wall": round(wall, 2), "cpu": round(u + s, 2), "user": round(u, 2), "sys": round(s, 2), "maxrss_mib": rss // 1024,
           "alloc": alloc(store), "alloc_auth": alloc(store, ("plan-cache", "remote-cache")), "changes": len(ch), "plan": plan,
           "planned_bytes": (r.get("planned") or {}).get("bytes"), "disc_verify_s": (r.get("discovery") or {}).get("verify_seconds")}
    for k in ("seconds", "candidate_seconds", "encode_seconds", "encodes", "search_seconds", "apply_seconds", "heap_mib", "options",
              "components", "evals", "work_bytes", "applied", "failed", "written", "reuse", "prepared_encodes"):
        row[k] = r.get(k)
    if os.environ.get("DF32_VERIFY") == "1":
        vrc, vw, vu, vs, _ = run([binary, "verify", "-store", str(store), "-deep"], work / "verify.out", work / "verify.err")
        row["verify_rc"], row["verify_wall"] = vrc, round(vw, 2)
    if os.environ.get("DF32_READS"):  # SUMS.json from ingest.py: signed GET of every object (reads.py)
        rd = subprocess.run([sys.executable, "-I", str(Path(__file__).resolve().parent / "reads.py"), binary, str(store),
                             os.environ["DF32_READS"]], capture_output=True, text=True)
        row["reads_rc"], row["reads"] = rd.returncode, (rd.stdout.strip() or rd.stderr.strip()[-300:])
    (work / "row.json").write_text(json.dumps(row))
    with open(outp, "a") as f:
        f.write(json.dumps(row) + "\n")
    print(json.dumps({k: row[k] for k in ("label", "rc", "wall", "cpu", "maxrss_mib", "alloc", "alloc_auth", "changes", "plan", "planned_bytes", "candidate_seconds", "encode_seconds", "disc_verify_s", "search_seconds", "apply_seconds", "heap_mib", "encodes")}))


if __name__ == "__main__":
    main()
