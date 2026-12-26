"""holdout.py NEW PIN DATA WORK ROUNDS SET...: the plan of HOLDOUT.md. One JSON line per arm and round on stdout."""
import json, os, shutil, subprocess, sys, time

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import threeway

new, pin, data, work, rounds = *map(os.path.abspath, sys.argv[1:5]), int(sys.argv[5])
env = dict(os.environ, GIT_CONFIG_NOSYSTEM="1", HOME=work, GIT_AUTHOR_NAME="x", GIT_AUTHOR_EMAIL="x@x", GIT_COMMITTER_NAME="x", GIT_COMMITTER_EMAIL="x@x")


def run(*a, ok=(0,), cwd=None):
    """Runs a command: its output, seconds, and bytes written to the block layer, its children included."""
    t = time.perf_counter()
    p = subprocess.Popen(a, stdout=subprocess.PIPE, stderr=subprocess.PIPE, env=env, cwd=cwd, text=True)
    out, err = p.stdout.read(), p.stderr.read()
    _, status, use = os.wait4(p.pid, 0)
    p.returncode = os.waitstatus_to_exitcode(status)
    if p.returncode not in ok:
        raise SystemExit(f"{a}: {p.returncode} {err}")
    return out, time.perf_counter() - t, use.ru_oublock * 512


def size(d):
    return int(subprocess.check_output(["du", "-s", "--block-size=1", d]).split()[0])


def tree(exe, store, cmd, *a, **k):
    out, s, w = run(exe, "tree", cmd, "-store", store, *a, **k)
    return (json.loads(out) if out.strip() else None), s, w


def flat(m):
    return {p: v for p, (v, _) in m.items()}


def sides(exe, store, src):
    base, _, _ = tree(exe, store, "import", src + "/base")
    t = base["root"]["tree"]
    f, fs, fw = tree(exe, store, "fork", t)
    tree(exe, store, "sync", src + "/ours", t)
    tree(exe, store, "sync", src + "/theirs", f["tree"])
    return t, f["tree"], fs, fw


def copy(src, w):
    _, s, b = run("cp", "-a", src + "/base", w + "/copy")
    return {"branch_s": s, "branch_written": b, "bytes": size(w + "/copy")}


def native(src, w, want, clash):
    st = w + "/st"
    t, f, fs, fw = sides(new, st, src)
    before = size(st)
    plan, ps, pw = tree(new, st, "merge", "-plan", t, f, ok=(1,))
    got = sorted(c["path"] for c in plan["conflicts"])
    res, ms, mw = tree(new, st, "merge", "-prefer", "ours", t, f)
    after = size(st)
    run(new, "tree", "delete", "-store", st, f)
    run(new, "gc", "-store", st)
    run(new, "repack", "-store", st)
    tree(new, st, "check", t)
    run(new, "tree", "export", "-store", st, "-out", w + "/out", t)
    return {"branch_s": fs, "branch_written": fw, "plan_s": ps, "merge_s": ms, "merge_written": mw, "store": before, "grown": after - before, "settled": size(st),
            "conflicts": len(got), "conflicts_right": got == clash, "exact": threeway.read(w + "/out") == want, "resolved": res["resolved"], "changes": res["changes"]}


def old(src, w, want, clash):
    st = w + "/st"
    t, f, fs, fw = sides(pin, st, src)
    before = size(st)
    steps = [run(pin, "tree", "export", "-store", st, "-gen", g, "-out", f"{w}/x{n}", x)[1:] for n, g, x in (("b", "1", t), ("o", "2", t), ("t", "2", f))]
    steps.append(run(sys.executable, HERE + "/threeway.py", w + "/xb", w + "/xo", w + "/xt", w + "/xm")[1:])
    steps.append(tree(pin, st, "sync", w + "/xm", t)[1:])
    after = size(st)
    run(pin, "tree", "delete", "-store", st, f)
    run(pin, "gc", "-store", st)
    run(pin, "repack", "-store", st)
    run(pin, "tree", "export", "-store", st, "-out", w + "/out", t)
    return {"branch_s": fs, "branch_written": fw, "merge_s": sum(x[0] for x in steps), "merge_written": sum(x[1] for x in steps), "steps_s": [round(x[0], 3) for x in steps],
            "store": before, "grown": after - before, "settled": size(st), "exact": threeway.read(w + "/out") == want}


def git(src, w, want, clash):
    r = w + "/git"
    run("git", "init", "-q", "-b", "main", r)

    def commit(side):
        for n in os.listdir(r):
            if n != ".git":
                p = os.path.join(r, n)
                shutil.rmtree(p) if os.path.isdir(p) and not os.path.islink(p) else os.remove(p)
        run("cp", "-a", f"{src}/{side}/.", r)
        run("git", "add", "-Af", ".", cwd=r)
        run("git", "commit", "-qm", side, cwd=r)
    commit("base")
    run("git", "branch", "theirs", cwd=r)
    commit("ours")
    _, s, b = run("git", "worktree", "add", "-q", w + "/wt", "theirs", cwd=r)
    run("git", "worktree", "remove", "--force", w + "/wt", cwd=r)
    run("git", "checkout", "-qf", "theirs", cwd=r)
    commit("theirs")
    run("git", "checkout", "-qf", "main", cwd=r)
    _, ms, mw = run("git", "merge", "-q", "-s", "ort", "-X", "ours", "-X", "no-renames", "-m", "m", "theirs", cwd=r, ok=(0, 1))
    return {"branch_s": s, "branch_written": b, "merge_s": ms, "merge_written": mw, "store": size(r + "/.git")}


def moved(src, w, want, clash):
    """A directory renamed in a working copy, with and without a track file."""
    b, th = threeway.read(src + "/base"), threeway.read(src + "/theirs")
    hit = {}
    for p in b:
        if b[p][0] == "f" and th.get(p) != b[p] and p in th:
            d = os.path.dirname(p)
            while d:
                hit[d] = hit.get(d, 0) + 1
                d = os.path.dirname(d)
    n = {d: sum(p.startswith(d + "/") and b[p][0] == "f" for p in b) for d in hit}
    d = min((x for x in hit if n[x] >= 100 and hit[x] >= 3), key=lambda x: (n[x], x))
    out = {"directory": d, "files": n[d], "theirs_changed": hit[d]}
    for track in (True, False):
        st = f"{w}/st{track}"
        base, _, _ = tree(new, st, "import", src + "/base")
        t = base["root"]["tree"]
        f = tree(new, st, "fork", t)[0]["tree"]
        tree(new, st, "sync", src + "/theirs", t)
        flag = ["-track", f"{w}/track"] if track else []
        wc = f"{w}/wc{track}"
        tree(new, st, "export", *flag, "-out", wc, f)
        os.rename(f"{wc}/{d}", f"{wc}/{d}-renamed")
        mine = next(p for p in sorted(b) if p.startswith(d + "/") and b[p][0] == "f" and th.get(p) == b[p])
        with open(f"{wc}/{d}-renamed{mine[len(d):]}", "ab") as x:
            x.write(b"\nmine\n")
        sync, s, _ = tree(new, st, "sync", *flag, wc, f)
        m, _, _ = tree(new, st, "merge", "-plan", f, t, ok=(0, 1))
        out["tracked" if track else "untracked"] = {"sync_s": s, "read": sync["sync"]["bytes_read"], "moved": sync["sync"].get("moved", 0), "conflicts": len(m.get("conflicts", []))}
        if track and not m.get("conflicts"):
            tree(new, st, "merge", f, t)
            run(new, "tree", "export", "-store", st, "-out", w + "/mout", f)
            got = threeway.read(w + "/mout")
            to = lambda p: d + "-renamed" + p[len(d):] if p == d or p.startswith(d + "/") else p
            exp = {to(p): v for p, v in th.items()}
            exp[to(mine)] = ("f", b[mine][1], b[mine][2] + b"\nmine\n")
            out["exact"] = got == exp
    return out


arms = {"copy": copy, "native": native, "pin": old, "git": git, "moved": moved}
for r in range(rounds):
    for name in sys.argv[6:]:
        src = os.path.join(data, name)
        m, clash = threeway.merge(*(threeway.read(f"{src}/{x}") for x in ("base", "ours", "theirs")))
        order = list(arms)
        for arm in order[r % 5:] + order[: r % 5]:
            w = os.path.join(work, "w")
            shutil.rmtree(w, ignore_errors=True)
            os.makedirs(w)
            res = copy(src, w) if arm == "copy" else arms[arm](src, w, flat(m), clash)
            print(json.dumps({"set": name, "round": r, "arm": arm, "want_conflicts": len(clash), **res}), flush=True)
shutil.rmtree(os.path.join(work, "w"), ignore_errors=True)
