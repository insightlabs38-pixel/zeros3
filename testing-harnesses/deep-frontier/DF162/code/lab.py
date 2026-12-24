"""Interleaved lifecycle lab. usage: lab.py PIN CAND WORKDIR ROUNDS CORPUS SEQ [repack]
SEQ: layouts under CORPUS saved one after the other as generations of one tree, e.g. hf1,dcp4,dcp2x2
Arms: pin (tree import/sync), cand (checkpoint save), pin2 (pin again: A/A). Every generation is restored and compared byte for byte.
Per save: MB of new allocated files, bytes of the incremental bundle, wall, CPU, peak RSS; per restore of the last one: wall, CPU, warm and cold."""
import filecmp, json, os, shutil, statistics as st, subprocess, sys, tempfile, time
pin, cand, work, rounds, corpus, seq = sys.argv[1:7]; repack = "repack" in sys.argv[7:]
seq = seq.split(","); rounds = int(rounds)

def run(*a, out=None):
    t = time.monotonic(); p = subprocess.Popen(a, stdout=subprocess.PIPE if out is None else out, stderr=subprocess.PIPE)
    o = p.stdout.read() if out is None else b""; e = p.stderr.read(); _, s, u = os.wait4(p.pid, 0); p.returncode = s
    if s: sys.exit(f"{a}: {e.decode()}")
    return o, {"wall": time.monotonic() - t, "cpu": u.ru_utime + u.ru_stime, "rss": u.ru_maxrss / 1024}

def alloc(d):
    return sum(os.lstat(os.path.join(p, f)).st_blocks * 512 for p, _, fs in os.walk(d) for f in fs)

def same(a, b):
    c = filecmp.dircmp(a, b, ignore=[], hide=[])
    def ok(c): return not (c.left_only or c.right_only or c.funny_files) and all(filecmp.cmp(os.path.join(c.left, f), os.path.join(c.right, f), False) for f in c.common_files) and all(ok(x) for x in c.subdirs.values())
    return ok(c)

rows = {}
def note(key, arm, **v):
    for k, x in v.items(): rows.setdefault((key, k), {}).setdefault(arm, []).append(x)

arms = [("pin", pin), ("cand", cand), ("pin2", pin)]
for r in range(rounds):
    for arm, z in arms[r % 3:] + arms[:r % 3]:
        w = tempfile.mkdtemp(prefix=f"{arm}-", dir=work); s = f"{w}/s"; tree = None; was = 0
        for i, l in enumerate(seq):
            d = f"{corpus}/{l}"
            if arm == "cand": cmd = [z, "checkpoint", "save", "-store", s, d] + ([tree] if tree else [])
            else: cmd = [z, "tree", "sync", "-checksum", "-store", s, d, tree] if tree else [z, "tree", "import", "-store", s, d]
            o, u = run(*cmd); j = json.loads(o); tree = j["root"]["tree"]; now = alloc(s); key = f"{i + 1} {l}"
            note(key, arm, new_MB=(now - was) / 1e6, save_s=u["wall"], save_cpu=u["cpu"], save_rss=u["rss"]); was = now
            if i and r == 0:
                o, _ = run(z, "tree", "bundle-export", "-store", s, "-gen", str(i + 1), "-base", str(i), "-out", f"{w}/b{i}", tree)
                note(key, arm, transfer_MB=json.loads(o)["bundle_bytes"] / 1e6)
        if repack:
            _, u = run(z, "repack", "-store", s, "-apply", "-recompress", "-max-live-percent", "100", out=subprocess.DEVNULL)
            note("settled", arm, MB=alloc(s) / 1e6, repack_cpu=u["cpu"])
        for i, l in enumerate(seq):
            if r and i + 1 < len(seq): continue
            for mode in ("cold", "warm"):
                if mode == "cold":
                    os.sync(); open("/proc/sys/vm/drop_caches", "w").write("3")
                _, u = run(z, "tree", "export", "-store", s, "-gen", str(i + 1), "-out", f"{w}/o{i}{mode}", tree)
                if i + 1 == len(seq): note("restore " + l, arm, **{mode + "_s": u["wall"], mode + "_cpu": u["cpu"], mode + "_rss": u["rss"]})
            if not same(f"{corpus}/{l}", f"{w}/o{i}warm"): sys.exit(f"{arm}: generation {i + 1} differs")
        run(z, "verify", "-deep", "-store", s)
        shutil.rmtree(w)  # made by mkdtemp above
print(f"# {os.path.basename(corpus)} {','.join(seq)}: {rounds} rounds, medians; every generation of round 1 and the last of each round exact; verify -deep clean")
print(f"{'':34}{'pin':>10}{'cand':>10}{'pin2':>10}")
for (k, m), v in rows.items(): print(f"{k:20}{m:14}" + "".join(f"{st.median(v[a]):10.3f}" for a in ("pin", "cand", "pin2") if a in v))
