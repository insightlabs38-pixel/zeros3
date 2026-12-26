#!/usr/bin/env python3
"""remote.py WORK BIN DATA QUERIES.json MS: the reader alone and with a selection (facts there), through a proxy that adds MS milliseconds each way."""
import asyncio, statistics, sys, os, threading
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from lab import *
from bench import ask

work, z, data, queries, ms = sys.argv[1:6]
os.makedirs(work)
srv = Server(z, work + "/store", 9370)


async def pipe(r, w):
    q = asyncio.Queue()

    async def out():
        while True:
            at, b = await q.get()
            await asyncio.sleep(max(0, at - time.monotonic()))
            if b is None:
                return w.close()
            w.write(b)
            await w.drain()
    t = asyncio.create_task(out())
    try:
        while b := await r.read(1 << 18):
            q.put_nowait((time.monotonic() + float(ms) / 1e3, b))
    except ConnectionError:
        pass
    q.put_nowait((time.monotonic() + float(ms) / 1e3, None))
    await t


async def serve():
    async def conn(r, w):
        await asyncio.sleep(2 * float(ms) / 1e3)  # the handshake
        r2, w2 = await asyncio.open_connection("127.0.0.1", 9370)
        await asyncio.gather(pipe(r, w2), pipe(r2, w), return_exceptions=True)
    await (await asyncio.start_server(conn, "127.0.0.1", 9371)).serve_forever()


threading.Thread(target=lambda: asyncio.run(serve()), daemon=True).start()
q = json.load(open(queries))
for t in q:
    put(srv, "lake", t, data + "/" + t)
far = Server.__new__(Server)
far.__dict__.update(srv.__dict__, port=9371, url="http://127.0.0.1:9371")
time.sleep(0.5)
for t in q:
    hive = any("=" in p for p, _, _ in os.walk(data + "/" + t))
    for label, (cols, where) in q[t].items():
        w = {"alone": [], "selection": [], "open": []}
        srv.end(srv.open("s3://lake/" + t, where, cols))
        for _ in range(3):
            t0 = time.time()
            a = ask("duckdb", far, "s3://lake/" + t, hive, cols, where)
            t1 = time.time()
            v = far.open("s3://lake/" + t, where, cols)
            t2 = time.time()
            assert a == ask("duckdb", far, "s3://%s/t" % v["bucket"], hive, cols, where)
            w["alone"].append(t1 - t0)
            w["selection"].append(time.time() - t1)
            w["open"].append(t2 - t1)
            srv.end(v)
        print(t, label, {k: round(statistics.median(x), 3) for k, x in w.items()}, flush=True)
