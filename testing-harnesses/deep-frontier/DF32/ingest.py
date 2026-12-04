#!/usr/bin/env python3
"""DF32: build the DF28 signed-S3 workload store once (ingest only) and leave it as a fixture.

usage: ingest.py BINARY CORPUS WORK
Uses DF28/s3lane.py's workload, server and client unchanged (346.4 MB, 336 objects, 4 PUT streams).
Writes WORK/store and WORK/sums.json (key -> SHA-256) for later exact read checks.
"""
import hashlib, json, subprocess, sys, time
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent.parent / "DF28"))
import s3lane  # noqa: E402


def main():
    binary, corpus, work = sys.argv[1:4]
    work = Path(work)
    subprocess.run(["rm", "-rf", str(work)], check=True)
    store = work / "store"
    store.mkdir(parents=True)
    items = list(s3lane.workload(corpus))
    sums = {k: hashlib.sha256(s3lane.body(v)).hexdigest() for k, v in items}
    with open(work / "server.log", "ab") as log, s3lane.Server("zeros3", binary, store, log):
        s3 = s3lane.client(4)
        s3.create_bucket(Bucket=s3lane.BUCKET)
        groups = {}
        for k, v in items:
            groups.setdefault(k.rsplit("/", 1)[0], []).append((k, v))
        t0 = time.perf_counter()
        with ThreadPoolExecutor(4) as ex:
            list(ex.map(lambda g: [s3.put_object(Bucket=s3lane.BUCKET, Key=k, Body=s3lane.body(v)) for k, v in g], groups.values()))
        print(json.dumps({"phase": "ingest", "put_s": time.perf_counter() - t0, "objects": len(items),
                          "logical": sum(len(s3lane.body(v)) for _, v in items), "alloc": s3lane.alloc(store)}), flush=True)
        time.sleep(2)
    (work / "sums.json").write_text(json.dumps(sums, indent=0, sort_keys=True))


if __name__ == "__main__":
    main()
