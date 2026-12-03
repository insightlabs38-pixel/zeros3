#!/usr/bin/env python3
"""F13 claim audit: allocation of a fresh, empty ZeroS3 store, measured the way
C1/C19 measure stores (sum of st_blocks*512 over the store tree).

Usage: python3 -I empty_store_alloc.py <zeros3 binary> <new empty dir>
"""
import os, pathlib, socket, subprocess, sys, time

binary, store = sys.argv[1], pathlib.Path(sys.argv[2]) / "store"
env = {**os.environ, "AWS_ACCESS_KEY_ID": "f13-local-key", "AWS_SECRET_ACCESS_KEY": "f13-local-disposable-secret"}
with socket.socket() as a:
    a.bind(("127.0.0.1", 0))
    port = a.getsockname()[1]
p = subprocess.Popen([binary, "serve", "-store", str(store), "-addr", f"127.0.0.1:{port}"], env=env,
                     stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
for _ in range(150):
    try:
        socket.create_connection(("127.0.0.1", port), timeout=.1).close()
        break
    except OSError:
        time.sleep(.02)
time.sleep(1)
alloc = lambda: sum(x.lstat().st_blocks * 512 for x in (store, *store.rglob("*")))
print("running", alloc())
p.terminate()
p.wait(5)
print("stopped", alloc())
