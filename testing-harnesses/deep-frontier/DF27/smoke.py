#!/usr/bin/env python3
"""DF27 real-binary smoke: `zeros3 serve -maintenance optimize`, SigV4-signed PUT/GET over HTTP, the
maintenance status endpoint, restart, and an older binary's deep verify of the result.
usage: smoke.py NEW_BIN OLD_BIN CORPUS_DIR WORKDIR"""
import datetime
import hashlib
import hmac
import json
import os
import subprocess
import sys
import time
import urllib.request

AK, SK, REGION = "AKIAZEROS3EXAMPLE01", "zeros3exampleSecretKeyForM1TestingOnly01", "us-east-1"
PORT = 19427
OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))  # never route loopback through a proxy


def sign(method, path, body):
    now = datetime.datetime.now(datetime.timezone.utc)
    amz, day = now.strftime("%Y%m%dT%H%M%SZ"), now.strftime("%Y%m%d")
    h = hashlib.sha256(body).hexdigest()
    host = f"127.0.0.1:{PORT}"
    canon = f"{method}\n{path}\n\nhost:{host}\nx-amz-content-sha256:{h}\nx-amz-date:{amz}\n\nhost;x-amz-content-sha256;x-amz-date\n{h}"
    scope = f"{day}/{REGION}/s3/aws4_request"
    sts = f"AWS4-HMAC-SHA256\n{amz}\n{scope}\n{hashlib.sha256(canon.encode()).hexdigest()}"
    k = ("AWS4" + SK).encode()
    for part in (day, REGION, "s3", "aws4_request"):
        k = hmac.new(k, part.encode(), hashlib.sha256).digest()
    sig = hmac.new(k, sts.encode(), hashlib.sha256).hexdigest()
    return {"x-amz-date": amz, "x-amz-content-sha256": h,
            "Authorization": f"AWS4-HMAC-SHA256 Credential={AK}/{scope}, SignedHeaders=host;x-amz-content-sha256;x-amz-date, Signature={sig}"}


def req(method, path, body=b""):
    r = urllib.request.Request(f"http://127.0.0.1:{PORT}{path}", data=body if method in ("PUT", "POST") else None,
                               method=method, headers=sign(method, path, body))
    with OPENER.open(r, timeout=600) as resp:
        return resp.read()


def serve(bin_, store):
    p = subprocess.Popen([bin_, "serve", "-store", store, "-addr", f"127.0.0.1:{PORT}", "-maintenance", "optimize",
                          "-maintenance-interval", "0", "-optimize-settle", "2s", "-optimize-max-delay", "10s",
                          "-access-key", AK, "-secret-key", SK, "-region", REGION],
                         stdout=subprocess.DEVNULL, stderr=open(store + ".log", "a"))
    for _ in range(100):
        try:
            req("GET", "/")
            return p
        except Exception:
            time.sleep(0.1)
    p.kill()
    raise SystemExit("server did not start")


def status():
    return json.loads(req("GET", "/_zeros3/v1/maintenance"))["optimize"]


def wait_drained(limit=300):
    t0 = time.time()
    while time.time() - t0 < limit:
        st = status()
        if not st["running"] and st["pending_families"] == 0 and not st.get("pending_whole_store"):
            return st
        time.sleep(0.5)
    raise SystemExit(f"not drained: {st}")


def main():
    new, old, corpus, work = sys.argv[1:5]
    store = os.path.join(work, "store")
    files = sorted(f for f in os.listdir(corpus) if f.startswith(("mime-db", "typescript")))
    p = serve(new, store)
    want = {}
    try:
        req("PUT", "/b")
        for f in files:
            body = open(os.path.join(corpus, f), "rb").read()
            fam = f.split("-")[0]
            key = f"/b/{fam}/{f}"
            req("PUT", key, body)
            want[key] = hashlib.sha256(body).hexdigest()
        st1 = wait_drained()
        for key, sha in want.items():
            assert hashlib.sha256(req("GET", key)).hexdigest() == sha, key
    finally:
        p.terminate()
        p.wait(60)
    p = serve(new, store)
    try:
        st2 = wait_drained()
        for key, sha in want.items():
            assert hashlib.sha256(req("GET", key)).hexdigest() == sha, key
    finally:
        p.terminate()
        p.wait(60)
    bodies = len(os.listdir(os.path.join(store, "bodies"))) if os.path.isdir(os.path.join(store, "bodies")) else 0
    v = subprocess.run([old, "verify", "-store", store, "-deep"], capture_output=True, text=True)
    out = {"objects": len(want), "first": {k: st1[k] for k in ("slices", "converged", "failures", "max_waited_seconds")},
           "first_last": st1.get("last"), "restart": {k: st2[k] for k in ("slices", "converged", "failures")},
           "restart_last": st2.get("last"), "record_shards": bodies, "old_verify_rc": v.returncode,
           "old_verify_tail": (v.stdout + v.stderr).strip().splitlines()[-3:]}
    print(json.dumps(out, indent=1))
    assert v.returncode == 0 and st1["failures"] == 0 and st2["last"]["applied"] == 0


if __name__ == "__main__":
    main()
