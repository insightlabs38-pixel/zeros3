"""E3: server cost of reader queries, interleaved arms on one host, serial. Each round starts every arm's server fresh
(engine caches empty, OS page cache warm after round 1) and runs every query once per reader; deltas of the server
process: CPU seconds, rchar (bytes the server read through syscalls) and peak RSS; client wall. Arms are
(binary, store) pairs; an A/A pair uses the same binary and store twice."""
import argparse, json, os, subprocess, sys, time
sys.path.insert(0, "/home/user/work/code")
import zs
ap = argparse.ArgumentParser()
ap.add_argument("--arms", required=True)   # name=binary:store,...
ap.add_argument("--keys", required=True)   # comma list of bucket/key
ap.add_argument("--queries", default="meta,flag,fare,three,full")
ap.add_argument("--readers", default="pyarrow,pyarrow-nobuf,duckdb")
ap.add_argument("--rounds", type=int, default=5)
ap.add_argument("--proxy", default="")      # log requests of the first round through the counting proxy
a = ap.parse_args()
arms = [(n, *v.split(":")) for n, v in (x.split("=") for x in a.arms.split(","))]
keys = a.keys.split(",")
port = 9320
for r in range(a.rounds):
    order = arms if r % 2 == 0 else list(reversed(arms))
    for name, binary, store in order:
        p = zs.serve(f"{zs.WORK}/bin/zeros3-{binary}", store, port)
        try:
            for reader in a.readers.split(","):
                for q in a.queries.split(","):
                    if reader == "duckdb" and q == "meta": pass
                    c0, io0 = zs.proc_cpu(p.pid), zs.proc_io(p.pid)
                    t0 = time.perf_counter()
                    cport = port
                    if a.proxy and r == 0:
                        subprocess.run(["curl", "-s", f"http://127.0.0.1:9100/_proxy/rotate?log={a.proxy}/{name}-{reader}-{q}.jsonl"], check=True)
                        cport = 9100
                    out = subprocess.run([f"{zs.WORK}/venv/bin/python", "-I", f"{zs.WORK}/code/q_parquet.py", "--reader", reader, "--port", str(cport), "--q", q, *keys],
                                         capture_output=True, text=True, env=zs.LABENV)
                    if out.returncode: raise SystemExit(out.stderr)
                    res = json.loads(out.stdout)
                    io1 = zs.proc_io(p.pid)
                    res.update(arm=name, round=r, server_cpu_s=round(zs.proc_cpu(p.pid) - c0, 4), rchar=io1["rchar"] - io0["rchar"],
                               read_bytes=io1["read_bytes"] - io0["read_bytes"], wall_total_s=round(time.perf_counter() - t0, 4))
                    print(json.dumps(res), flush=True)
            res = {"arm": name, "round": r, "rss": zs.proc_rss(p.pid)}
            print(json.dumps(res), flush=True)
        finally:
            zs.stop(p)
