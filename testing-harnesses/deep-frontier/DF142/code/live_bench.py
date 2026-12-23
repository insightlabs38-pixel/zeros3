#!/usr/bin/env python3
"""Planned handoff of a serving store: client-visible outages. One reader and one writer poll the endpoint all the time.
Steps: prepare (serving) - stop - seal - serve S read-only - move - stop - serve D. Compared with: stop - cp -a, sync, diff -r - serve D.
Every acknowledged PUT must read back from D.
usage: live_bench.py CAND STORE ROUNDS SCRATCH"""
import datetime, hashlib, hmac, http.client, json, os, shutil, statistics, subprocess, sys, threading, time

CAND, STORE, ROUNDS, SCRATCH = sys.argv[1], sys.argv[2], int(sys.argv[3]), sys.argv[4]
AK, SK, PORT = "test", "testsecret", 9821


def call(method, path, body=b""):
    now = datetime.datetime.now(datetime.timezone.utc).strftime("%Y%m%dT%H%M%SZ")
    h = {"host": f"127.0.0.1:{PORT}", "x-amz-content-sha256": hashlib.sha256(body).hexdigest(), "x-amz-date": now}
    signed = ";".join(sorted(h))
    canon = "\n".join([method, path, "", *(f"{k}:{h[k]}" for k in sorted(h)), "", signed, h["x-amz-content-sha256"]])
    scope = f"{now[:8]}/us-east-1/s3/aws4_request"
    k = ("AWS4" + SK).encode()
    for p in (now[:8], "us-east-1", "s3", "aws4_request"):
        k = hmac.new(k, p.encode(), hashlib.sha256).digest()
    sts = "\n".join(["AWS4-HMAC-SHA256", now, scope, hashlib.sha256(canon.encode()).hexdigest()])
    h["authorization"] = f"AWS4-HMAC-SHA256 Credential={AK}/{scope}, SignedHeaders={signed}, Signature={hmac.new(k, sts.encode(), hashlib.sha256).hexdigest()}"
    c = http.client.HTTPConnection("127.0.0.1", PORT, timeout=5)
    try:
        c.request(method, path, body, h)
        r = c.getresponse()
        return r.status, r.read()
    except OSError:
        return 0, b""
    except http.client.HTTPException:
        return 0, b""
    finally:
        c.close()


def serve(d):
    p = subprocess.Popen([CAND, "serve", "-store", d, "-addr", f"127.0.0.1:{PORT}", "-access-key", AK, "-secret-key", SK], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    return p


def stop(p):
    p.terminate()
    p.wait()


class Poll(threading.Thread):
    def __init__(self, fn):
        super().__init__()
        self.fn, self.ok, self.done = fn, [], threading.Event()

    def run(self):
        i = 0
        while not self.done.is_set():
            if self.fn(i):
                self.ok.append(time.monotonic())
            i += 1
            time.sleep(0.002)

    def gaps(self):  # outages longer than 20 ms
        return sorted((round(b - a, 3) for a, b in zip(self.ok, self.ok[1:]) if b - a > 0.02), reverse=True)


def trial(mode, r):
    t = f"{SCRATCH}/{mode}-{r}"
    S, D = t + "/S", t + "/D"
    os.makedirs(t)
    subprocess.check_call(["cp", "-a", STORE, S])
    srv, acked = serve(S), {}
    while call("PUT", "/live")[0] != 200:
        time.sleep(0.01)
    call("PUT", "/live/fixed", b"fixed")

    def put(i):
        b = b"%d-%d" % (r, i)
        if call("PUT", f"/live/k{i}", b)[0] == 200:
            acked[f"k{i}"] = b
            return True

    rd, wr = Poll(lambda i: call("GET", "/live/fixed") == (200, b"fixed")), Poll(put)
    rd.start(), wr.start()
    time.sleep(0.3)
    q = lambda *a: subprocess.check_call(a, stdout=subprocess.DEVNULL)
    if mode == "handoff":
        q(CAND, "handoff", "prepare", "-store", S, "-dest", D)
        stop(srv)
        q(CAND, "handoff", "seal", "-store", S)
        srv = serve(S)
        q(CAND, "handoff", "move", "-store", S, "-dest", D)
        stop(srv)
    else:
        stop(srv)
        q("cp", "-a", S, D), q("sync", "-f", D), q("diff", "-r", S, D)
    srv = serve(D)
    n = len(wr.ok)
    end = time.monotonic() + 10
    while len(wr.ok) < n + 20 and time.monotonic() < end:
        time.sleep(0.01)
    for p in (rd, wr):
        p.done.set(), p.join()
    lost = [k for k, b in acked.items() if call("GET", f"/live/{k}") != (200, b)]
    stop(srv)
    assert not lost, lost[:5]
    shutil.rmtree(t)
    return {"mode": mode, "acked": len(acked), "read_gaps_s": rd.gaps()[:4], "write_gap_s": wr.gaps()[0]}


rows = [trial(m, r) for r in range(ROUNDS) for m in (("handoff", "copy") if r % 2 == 0 else ("copy", "handoff"))]
for r in rows:
    print(json.dumps(r))
for m in ("handoff", "copy"):
    x = [r for r in rows if r["mode"] == m]
    print(m, "write outage", statistics.median(r["write_gap_s"] for r in x), "longest read outage", statistics.median((r["read_gaps_s"] or [0])[0] for r in x))
