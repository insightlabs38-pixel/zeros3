#!/usr/bin/env python3
"""kills.py ZEROS3 STORE VOLUME ROUNDS STATES...   Kills checkouts of one disk with SIGKILL at random times and asks for a random generation next.
After each kill the disk is either the old generation, or its receipt says that it is being changed. Whole results are compared."""
import json, os, random, signal, subprocess, sys, tempfile, time
z, store, vol, rounds, states = sys.argv[1], sys.argv[2], sys.argv[3], int(sys.argv[4]), sys.argv[5:]
gens = json.loads(subprocess.run([z, "volume", "generations", "-store", store, vol], capture_output=True, check=True).stdout)
rng = random.Random(209); d = tempfile.mkdtemp(dir=os.path.dirname(os.path.abspath(store))); disk = d + "/disk"; rc = d + "/.disk.zeros3"
srv = subprocess.Popen([z, "serve", "-store", store, "-addr", "127.0.0.1:9491"], stderr=subprocess.DEVNULL); time.sleep(1)
same = lambda i: subprocess.run(["cmp", "-s", disk, states[i]]).returncode == 0
def go(i, wait=None):
    p = subprocess.Popen([z, "volume", "checkout", "-endpoint", "http://127.0.0.1:9491", "-gen", str(gens[i]), "-out", disk, vol], stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True)
    if wait is not None:
        time.sleep(wait); p.send_signal(signal.SIGKILL)
    o, e = p.communicate(); return p.returncode, o, e
seen = dict(untouched=0, announced=0, done=0, finished=0, resumed=0)
try:
    at = 0; assert go(0)[0] == 0
    for r in range(rounds):
        i = rng.choice([k for k in range(len(states)) if k != at])
        fresh = r % 6 == 5
        if fresh: os.remove(disk)
        code, _, _ = go(i, rng.uniform(.005, .16))
        if code == 0: seen["done"] += 1; assert same(i); at = i; continue
        st = json.loads(open(rc).readline())
        if "file" not in st: seen["announced"] += 1
        elif not os.path.exists(disk): assert fresh
        elif same(at): seen["untouched"] += 1
        else: assert same(i) and st["generation"] == gens[i], "a changed disk without a word"
        j = rng.randrange(len(states)); code, o, e = go(j); assert code == 0, e
        res = json.loads(o); seen["finished"] += res.get("finished_interrupted", False); seen["resumed"] += res["resumed_bytes"] > 0
        assert same(j), res; at = j
    print(json.dumps(dict(rounds=rounds, wrong=0, **seen)))
finally:
    srv.terminate(); srv.wait(); subprocess.run(["rm", "-rf", d])
