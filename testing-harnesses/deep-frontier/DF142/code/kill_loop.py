#!/usr/bin/env python3
"""kill_loop.py CAND PIN STORE ROUNDS SCRATCH [SEED]: SIGKILL `handoff move` at random times.

After every kill at most one of source, staging and destination may take a
writer, asked of both the candidate and the older (pin) build with `gc` (a dry
run that opens the store as its writer). A rerun must finish the move exactly.
"""
import collections, filecmp, json, os, random, shutil, subprocess, sys, time

cand, pin, store, rounds, scratch = sys.argv[1], sys.argv[2], sys.argv[3], int(sys.argv[4]), sys.argv[5]
random.seed(int(sys.argv[6]) if len(sys.argv) > 6 else 142)


def writer(b, d):
    return os.path.exists(d + "/FORMAT.json") and subprocess.run([b, "gc", "-store", d], capture_output=True).returncode == 0


def tree(d):
    out = {}
    for r, _, fs in os.walk(d):
        for f in fs:
            p = os.path.join(r, f)
            out[os.path.relpath(p, d)] = p
    return out


base = os.path.join(scratch, "S")
shutil.copytree(store, base)
pristine = open(base + "/FORMAT.json").read()
t = time.time()
dst = os.path.join(scratch, "D")
full = subprocess.run([cand, "handoff", "move", "-store", base, "-dest", dst], capture_output=True, text=True, check=True)
span = time.time() - t
states, multi, reuse = collections.Counter(), 0, 0
shutil.rmtree(dst)
for i in range(rounds):
    src, dst = os.path.join(scratch, f"S{i}"), os.path.join(scratch, f"D{i}")
    shutil.copytree(store, src)
    p = subprocess.Popen([cand, "handoff", "move", "-store", src, "-dest", dst], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    time.sleep(random.uniform(0, span * 1.1))
    p.kill()
    p.wait()
    who = {}
    for name, b in (("cand", cand), ("pin", pin)):
        w = [n for n, d in (("source", src), ("stage", dst + ".handoff"), ("dest", dst)) if writer(b, d)]
        who[name] = "+".join(w) or "none"
        multi += len(w) > 1
    states[f"cand={who['cand']} pin={who['pin']}"] += 1
    rep = json.loads(subprocess.run([cand, "handoff", "move", "-store", src, "-dest", dst], capture_output=True, text=True, check=True).stdout)
    reuse += rep.get("reused_bytes", 0) > 0
    a, b = tree(src), tree(dst)
    skip = {"LOCK", "HANDOFF.json", "FORMAT.json", "segments.lock"}
    bad = [k for k in (a.keys() | b.keys()) - skip if not k.startswith("tmp/") and (k not in a or k not in b or not filecmp.cmp(a[k], b[k], shallow=False))]
    assert not bad, bad[:5]
    assert open(dst + "/FORMAT.json").read() == pristine
    assert not [n for n in os.listdir(src) + os.listdir(dst) if n.startswith("zs3-")]
    assert writer(cand, dst) and writer(pin, dst) and not writer(cand, src) and not writer(pin, src)
    shutil.rmtree(src)
    shutil.rmtree(dst)
print(json.dumps({"rounds": rounds, "move_s": round(span, 3), "two_writers": multi, "reruns_that_reused": reuse, "writer_after_kill": dict(states)}, indent=1))
