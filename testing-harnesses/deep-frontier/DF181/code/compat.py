"""usage: compat.py PIN NEW WORKDIR: one series between servers and by clients of both engines"""
import itertools
from replica import *

pin, new, work = sys.argv[1:4]
shutil.rmtree(work, ignore_errors=True)
os.makedirs(work)
store, series, want = make(pin, work, SETS["dev"], "changed")
z = {"pin": pin, "new": new}
for n, (src, dst, client) in enumerate(itertools.product(z, z, z)):
    B = Server(z[dst], f"{work}/b{n}", 9403)
    for i in range(1, len(want) + 1):
        if i > 1:
            A.stop()
        A = Server(z[src], f"{store}{i}", 9402)
        r = json.loads(cli(z[client], "capture", "send", "-from", A.url, "-to", B.url, series)[0])
        assert r["status"] == "imported", (n, i, r)
    since = [m.get("since") is not None for m in r["members"] if m["kind"] == "snapshot"]
    _, u = cli(new, "replica", "status", "-from", A.url, "-to", B.url, series, ok=False)
    A.stop(), B.stop()
    compare(pin, B.store, series, want, f"{work}/out")
    print(f"source {src}, replica {dst}, client {client}: all captures equal, read by the pin; last snapshot as a difference: {since[0]}; `replica status` exit {u['code']} {u['err'].strip()[:110]}", flush=True)
shutil.rmtree(work)
