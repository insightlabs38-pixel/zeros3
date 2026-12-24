"""Replay a recorded request trace (proxy JSONL) against one arm's fresh server, one request at a time, and report
per request the server's rchar and CPU deltas. Bytes received are checked against the local file."""
import json, sys, os, time
sys.path.insert(0, "/home/user/work/code")
import zs
binary, store, trace, localdir = sys.argv[1:5]
reps = int(sys.argv[5]) if len(sys.argv) > 5 else 1
port = 9330; ep = f"http://127.0.0.1:{port}"
L = [json.loads(l) for l in open(trace) if '"GET"' in l]
p = zs.serve(f"{zs.WORK}/bin/zeros3-{binary}", store, port)
try:
    for rep in range(reps):
        for x in L:
            key = x["p"].lstrip("/")
            c0, io0 = zs.proc_cpu(p.pid), zs.proc_io(p.pid)
            b = zs.get(ep, key, x.get("r"))
            io1 = zs.proc_io(p.pid)
            local = open(os.path.join(localdir, os.path.basename(key)), "rb")
            r = x.get("r", "")
            if r:
                s, e = r.split("=")[1].split("-"); s = int(s); local.seek(s); want = local.read(len(b))
            else:
                want = local.read()
            assert b == want, (key, r)
            print(json.dumps({"rep": rep, "key": os.path.basename(key), "range": r, "bytes": len(b), "rchar": io1["rchar"] - io0["rchar"],
                              "cpu_us": round(1e6 * (zs.proc_cpu(p.pid) - c0))}))
finally:
    zs.stop(p)
