#!/usr/bin/env python3
"""lat.py WORK NEW ROUNDS: 4 KiB PUTs and GETs of one client, alone (twice), beside views and beside captures. WORK is one of lab.py's."""
import json, os, shutil, subprocess, sys, threading, time, uuid
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import lab

def main():
    w, z, rounds = os.path.abspath(sys.argv[1]), os.path.abspath(sys.argv[2]), int(sys.argv[3])
    tree, vol = json.load(open(os.path.join(w, "state.json")))
    all_ = {}
    arms = ["alone", "views", "alone2", "captures"]
    for r in range(rounds):
        for i in range(4):
            arm = arms[(i + r) % 4]
            store = os.path.join(w, "run")
            shutil.rmtree(store, ignore_errors=True)
            lab.run("cp", "-a", os.path.join(w, "base"), store)
            srv = lab.Server(z, store, 9207)
            stop, n = threading.Event(), [0]
            beside = subprocess.Popen([sys.executable, "-I", os.path.abspath(__file__), "beside", arm, tree, vol], stdout=subprocess.PIPE) if arm in ("views", "captures") else None
            c = lab.Client(9207)
            c.do("PUT", "/lat")
            time.sleep(0.3)
            t = {"put": [], "get": []}
            end = time.time() + 4
            k = 0
            while time.time() < end:
                b = os.urandom(4096)
                t0 = time.perf_counter()
                c.do("PUT", "/shop/docs/lat%d" % (k % 500), body=b)
                t1 = time.perf_counter()
                assert c.do("GET", "/shop/docs/lat%d" % (k % 500)) == b
                t["put"].append(t1 - t0)
                t["get"].append(time.perf_counter() - t1)
                k += 1
            ops = 0
            if beside:
                beside.terminate()
                ops = int(beside.communicate()[0] or 0)
            srv.stop()
            for op, l in t.items():
                all_.setdefault((arm, op), []).append(sorted(l))
            print(json.dumps({"arm": arm, "round": r, "requests": 2 * k, "beside": ops}), flush=True)
    med = lambda l: sorted(l)[len(l) // 2]
    for op in ("put", "get"):
        for arm in arms:
            ls = all_[arm, op]
            print(json.dumps({"op": op, "arm": arm, **{"p%s_ms" % p: round(1000 * med([l[int(len(l) * p / 100)] for l in ls]), 3) for p in (50, 99, 99.9)}}), flush=True)


def beside(arm, tree, vol):
    import signal
    n = [0]
    def out(*a):
        print(n[0], flush=True)
        os._exit(0)
    signal.signal(signal.SIGTERM, out)
    c, series = lab.Client(9207), str(uuid.uuid4())
    m = [{"name": "docs", "kind": "snapshot", "bucket": "shop", "prefix": "docs"}, {"name": "conf", "kind": "tree", "id": tree}, {"name": "disk", "kind": "volume", "id": vol}]
    while True:
        if arm == "views":
            v = c.view(m)
            c.reads(v["view"], [("disk.img", 4096 * i, 4096) for i in range(16)])
            c.do("DELETE", "/_zeros3/v1/view", {"view": v["view"]})
        else:
            q = {"version": 1, "series": series, "operation": str(uuid.uuid4())}
            if not n[0]:
                q.update(new=True, name="lat", members=m)
            c.do("POST", "/_zeros3/v1/capture", body=json.dumps(q).encode())
            c.do("POST", "/_zeros3/v1/capture", {"series": series, "prune": 1})
        n[0] += 1


if __name__ == "__main__":
    beside(*sys.argv[2:]) if sys.argv[1] == "beside" else main()
