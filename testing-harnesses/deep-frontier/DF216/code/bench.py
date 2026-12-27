"""Interleaved A/B of consumers of one generation: arms in random order per round, a fresh server per run (its peak RSS is that run's).
usage: bench.py STORE TREE GEN OUT.jsonl ROUNDS SPEC[,SPEC...] ARM[,ARM...] [lab.py options...]   ARM: pin-indep | cand-indep | cand-group"""
import json, random, subprocess, sys, os
store, tree, gen, out, rounds, specs, arms = sys.argv[1:8]; extra = sys.argv[8:]
bins = {"pin": "/home/user/bin/zeros3-pin", "cand": "/home/user/bin/zeros3-cand", "cand2": "/home/user/bin/zeros3-cand2"}
code = os.path.dirname(os.path.abspath(__file__)); py = "/home/user/venv/bin/python"
random.seed(216)
with open(out, "a") as f:
    for r in range(int(rounds)):
        runs = [(s, a) for s in specs.split(",") for a in arms.split(",")]; random.shuffle(runs)
        for spec, arm in runs:
            b, mode = arm.split("-")
            subprocess.run(["bash", f"{code}/serve.sh", bins[b], store, "9216"], check=True)
            p = subprocess.run([py, f"{code}/lab.py", "http://127.0.0.1:9216", tree, gen, spec, mode, *extra], capture_output=True, text=True)
            if p.returncode: print(p.stderr, file=sys.stderr); sys.exit(1)
            d = json.loads(p.stdout); d.update(arm=arm, round=r); f.write(json.dumps(d) + "\n"); f.flush()
            per = sorted(x["last"] for x in d["per"])
            print(f"{r} {spec:7s} {arm:10s} wall {d['wall']:6.2f} cpu {d['server_cpu']:5.2f} rchar {d['rchar_MB']:7.0f} hwm {d['rss_hwm_MB']:5d} last p50 {per[len(per)//2]:5.2f} first max {d['first_max']:.3f} {d.get('group',{}).get('reread_bytes','')}", flush=True)
    subprocess.run(["bash", f"{code}/serve.sh", "-", "x", "9216"])
