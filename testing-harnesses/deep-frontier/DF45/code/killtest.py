#!/usr/bin/env python3
"""DF45 plan-cache crash check (real process SIGKILL) and prior-reader check.
1. Build a store: trace epochs 0..6 (apply.test) with `authority optimize -apply` (binary A) after each.
2. N times: start `authority optimize` (plan only; it reads and writes plan-cache entries and may displace under
   a 1 MiB budget), SIGKILL it after a random delay; then an unkilled pass must succeed with the same plan
   digest as a cache-off pass of the same store (independent oracle), and the store must verify -deep.
3. Prior reader: the DF44 binary optimizes -apply and verifies the DF45-maintained store (entries named by kind
   it never reads); then A optimizes again (it never reads DF44's names) and verify -deep.
usage: python3 -I killtest.py SCRATCH TRACE CORPUS BIN DF44_BIN N"""
import hashlib, json, os, random, shutil, signal, subprocess, sys, time
S, TRACE, CORPUS, BIN, OLD, N = sys.argv[1], sys.argv[2], sys.argv[3], sys.argv[4], sys.argv[5], int(sys.argv[6])
store = os.path.join(S, "killstore"); shutil.rmtree(store, ignore_errors=True)
env0 = {k: v for k, v in os.environ.items() if not k.startswith("ZEROS3_")}
A = os.path.join(BIN, "A")
def run(cmd, **env):
    p = subprocess.run(cmd, capture_output=True, text=True, env=dict(env0, **env))
    return p
def plan(binary, **env):
    p = run([binary, "authority", "optimize", "-store", store], **env)
    assert p.returncode == 0, p.stderr[-2000:]
    r = json.loads(p.stdout)
    return hashlib.sha256(json.dumps(r.get("changes") or [], sort_keys=True).encode()).hexdigest()[:16], r.get("reuse") or {}
def verify(binary):
    p = run([binary, "verify", "-deep", "-json", "-store", store]); v = json.loads(p.stdout)
    return p.returncode == 0 and v.get("missing") == 0 and v.get("corrupt") == 0
for e in range(7):
    p = run([os.path.join(BIN, "apply.test"), "-test.run", "^TestDF45Apply$", "-test.count=1"], DF45_TRACE=TRACE, DF45_CORPUS=CORPUS, DF45_STORE=store, DF45_EPOCH=str(e))
    assert p.returncode == 0, p.stdout[-2000:]
    assert run([A, "authority", "optimize", "-store", store, "-apply"]).returncode == 0
oracle, _ = plan(A, ZEROS3_PLAN_CACHE="off")
rng = random.Random(4545); out = {"oracle": oracle, "kills": []}
for i in range(N):
    shutil.rmtree(os.path.join(store, "plan-cache"), ignore_errors=True) if i % 4 == 0 else None  # sometimes cold
    env = dict(env0, ZEROS3_PLAN_CACHE="1") if i % 2 else env0
    pr = subprocess.Popen([A, "authority", "optimize", "-store", store], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, env=env)
    d = rng.uniform(0.02, 0.45); time.sleep(d); killed = pr.poll() is None
    if killed:
        pr.send_signal(signal.SIGKILL)
    pr.wait()
    got, reuse = plan(A, **({"ZEROS3_PLAN_CACHE": "1"} if i % 2 else {}))
    tmp = [f for f in os.listdir(os.path.join(store, "plan-cache")) if f.startswith("tmp-")] if os.path.isdir(os.path.join(store, "plan-cache")) else []
    out["kills"].append({"i": i, "delay_s": round(d, 3), "killed": killed, "budget_mib": 1 if i % 2 else None, "plan": got, "same_as_oracle": got == oracle,
                         "corrupt": reuse.get("corrupt", 0), "tmp_left": len(tmp), "hits": reuse.get("option_hits"), "misses": reuse.get("option_misses")})
out["verify_after_kills"] = verify(A)
names = sorted(os.listdir(os.path.join(store, "plan-cache")))
out["entry_names_kind_prefixed"] = all(len(n) == 65 or n.startswith("tmp-") for n in names)
p = run([OLD, "authority", "optimize", "-store", store, "-apply"]); out["df44_optimize_rc"] = p.returncode
out["df44_verify"] = verify(OLD)
p = run([A, "authority", "optimize", "-store", store, "-apply"]); out["df45_after_df44_rc"] = p.returncode
out["df45_verify"] = verify(A)
out["all_ok"] = all(k["same_as_oracle"] for k in out["kills"]) and out["verify_after_kills"] and out["df44_optimize_rc"] == 0 and out["df44_verify"] and out["df45_after_df44_rc"] == 0 and out["df45_verify"]
print(json.dumps(out, indent=1))
