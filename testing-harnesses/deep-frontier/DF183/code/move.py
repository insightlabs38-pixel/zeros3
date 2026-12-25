#!/usr/bin/env python3
"""What clients see while a serving store moves to a new directory.
usage: move.py BIN PROBE STORE N SIZE ROUNDS SCRATCH MODE... ; one JSON line per run
  restart  prepare, stop, seal, serve read-only, move, stop, serve the new directory (the documented way of DF142)
  live     `handoff move -endpoint`: the serving process moves itself
  none     nothing moves (A/A control)
"""
import json, os, shutil, subprocess, sys, time

BIN, PROBE, STORE, N, SIZE, ROUNDS, SCRATCH = *sys.argv[1:4], sys.argv[4], sys.argv[5], int(sys.argv[6]), sys.argv[7]
PORT = 9821
ENV = dict(os.environ, AWS_ACCESS_KEY_ID="test", AWS_SECRET_ACCESS_KEY="testsecret")


def serve(d):
    return subprocess.Popen([BIN, "serve", "-store", d, "-addr", f"127.0.0.1:{PORT}"], env=ENV, stdout=subprocess.DEVNULL, stderr=open(f"{SCRATCH}/serve.log", "a"))


def stop(p):
    p.terminate()
    p.wait()


def rss(p):  # peak
    return int(next(l for l in open(f"/proc/{p.pid}/status") if l.startswith("VmHWM")).split()[1]) // 1024


def run(mode, r):
    t = f"{SCRATCH}/{mode}{r}"
    shutil.rmtree(t, ignore_errors=True)
    os.makedirs(t)
    S, D = t + "/S", t + "/D"
    subprocess.check_call(["cp", "-a", STORE, S])
    subprocess.check_call(["sync", "-f", S])
    srv = serve(S)
    time.sleep(0.8)
    w = subprocess.Popen([PROBE, "watch", "-addr", f"127.0.0.1:{PORT}", "-n", N, "-size", SIZE, "-long", os.environ.get("LONG", "150000000")], stdin=subprocess.PIPE, stdout=subprocess.PIPE)
    time.sleep(1.5)
    steps, t0 = {}, time.monotonic()

    def step(name, fn):
        a = time.monotonic()
        x = fn()
        steps[name] = round(time.monotonic() - a, 3)
        return x

    h = lambda *a: json.loads(subprocess.run([BIN, "handoff", *a], check=True, stdout=subprocess.PIPE, env=ENV).stdout)
    rep = None
    if mode == "restart":
        step("prepare", lambda: h("prepare", "-store", S, "-dest", D))
        step("stop", lambda: stop(srv))
        step("seal", lambda: h("seal", "-store", S))
        srv = serve(S)
        rep = step("move", lambda: h("move", "-store", S, "-dest", D))
        step("stop2", lambda: stop(srv))
        srv = serve(D)
    elif mode == "live":
        rep = step("move", lambda: h("move", "-store", S, "-dest", D, "-endpoint", f"http://127.0.0.1:{PORT}"))
    steps["total"] = round(time.monotonic() - t0, 3)
    time.sleep(1)
    w.stdin.close()
    res = json.loads(w.stdout.read())
    w.wait()
    res |= {"mode": mode, "steps": steps, "peak_rss_mb": rss(srv), "report": rep}
    stop(srv)
    if mode != "none":
        out = subprocess.run([BIN, "verify", "-deep", "-store", D], stdout=subprocess.PIPE, text=True)
        res["dest_verify_exit"] = out.returncode
    shutil.rmtree(t)
    print(json.dumps(res), flush=True)


for r in range(ROUNDS):
    for m in sys.argv[8:]:
        run(m, r)
