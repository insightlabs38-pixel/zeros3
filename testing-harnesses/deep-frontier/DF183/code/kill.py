#!/usr/bin/env python3
"""SIGKILL of the serving process at random times of a live move under readers and writers, then recovery.
usage: kill.py BIN PROBE STORE N SIZE ROUNDS LANES SCRATCH
Half of the rounds recover with the stopped `move`, half with a server started again on the source and the live one. Then every
acknowledged write must read back, the destination must verify, and the source must take no write."""
import json, os, random, shutil, subprocess, sys, threading, time

BIN, PROBE, STORE, N, SIZE = sys.argv[1:6]
ROUNDS, LANES, SCRATCH = int(sys.argv[6]), int(sys.argv[7]), sys.argv[8]
ENV = dict(os.environ, AWS_ACCESS_KEY_ID="test", AWS_SECRET_ACCESS_KEY="testsecret")
seen, bad, acks, mu = {}, [], 0, threading.Lock()


def one(i, port):
    global acks
    rng = random.Random(183000 + i)
    t = f"{SCRATCH}/k{i}"
    shutil.rmtree(t, ignore_errors=True)
    os.makedirs(t)
    S, D, ep = t + "/S", t + "/D", f"http://127.0.0.1:{port}"
    subprocess.check_call(["cp", "-a", STORE, S])
    log = open(f"{t}/log", "a")
    serve = lambda d: subprocess.Popen([BIN, "serve", "-store", d, "-addr", ep[7:], "-maintenance", "gc", "-maintenance-interval", "200ms"], env=ENV, stdout=log, stderr=log)
    cli = lambda *a: subprocess.run([BIN, "handoff", *a], env=ENV, stdout=subprocess.PIPE, stderr=log)
    srv = serve(S)
    time.sleep(0.4)
    w = subprocess.Popen([PROBE, "watch", "-addr", ep[7:], "-n", N, "-size", SIZE], stdin=subprocess.PIPE, stdout=subprocess.PIPE)
    time.sleep(0.2)
    mv = subprocess.Popen([BIN, "handoff", "move", "-store", S, "-dest", D, "-endpoint", ep], env=ENV, stdout=subprocess.PIPE, stderr=log)
    # Half of the kills wait for the seal: the steps after it take a small part of the whole.
    if rng.random() < 0.5:
        end = time.monotonic() + 5
        while not os.path.exists(S + "/HANDOFF.json") and time.monotonic() < end:
            time.sleep(0.001)
        time.sleep(rng.uniform(0, 0.12))
    else:
        time.sleep(rng.uniform(0, 0.45))
    srv.kill()
    srv.wait()
    mv.wait()
    st = json.loads(cli("status", "-store", S).stdout)["state"]
    live = i % 2 == 0
    if live:
        srv = serve(S)
        time.sleep(0.4)
        r = cli("move", "-store", S, "-dest", D, "-endpoint", ep)
    else:
        r = cli("move", "-store", S, "-dest", D)
        srv = serve(D)
        time.sleep(0.4)
    time.sleep(0.2)
    w.stdin.close()
    res = json.loads(w.stdout.read())
    w.wait()
    srv.terminate()
    srv.wait()
    ok = r.returncode == 0 and res["lost"] == 0 and "WRONG BYTES" not in res["reads"]["failed"]
    ok = ok and subprocess.run([BIN, "verify", "-deep", "-store", D], stdout=log, stderr=log).returncode == 0
    ok = ok and subprocess.run([BIN, "gc", "-apply", "-store", S], stdout=log, stderr=log).returncode != 0
    with mu:
        k = f"source {st}, recovered {'live' if live else 'stopped'}"
        seen[k] = seen.get(k, 0) + 1
        acks += res["acked"]
        if not ok:
            bad.append(i)
    if ok:
        shutil.rmtree(t)


def lane(k):
    for i in range(k, ROUNDS, LANES):
        one(i, 9840 + k)


ts = [threading.Thread(target=lane, args=(k,)) for k in range(LANES)]
[t.start() for t in ts]
[t.join() for t in ts]
print(json.dumps({"rounds": ROUNDS, "killed_when": dict(sorted(seen.items())), "acknowledged_writes": acks, "failed_rounds": bad}))
