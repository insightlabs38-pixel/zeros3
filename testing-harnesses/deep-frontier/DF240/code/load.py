# load.py URL THREADS SECONDS LABEL: GETs of one presigned URL on keep-alive connections; latency percentiles as JSON
import sys, time, threading, json, http.client, urllib.parse
url, n, secs, label = sys.argv[1], int(sys.argv[2]), float(sys.argv[3]), sys.argv[4]
u = urllib.parse.urlsplit(url); target = u.path + "?" + u.query
lat, lock, stop = [], threading.Lock(), time.time() + secs
nbytes = [0]
def run():
    c = http.client.HTTPConnection(u.hostname, u.port)
    mine, b = [], 0
    while time.time() < stop:
        t = time.perf_counter(); c.request("GET", target); r = c.getresponse(); d = r.read()
        if r.status != 200: raise SystemExit(r.status)
        mine.append(time.perf_counter() - t); b += len(d)
    with lock: lat.extend(mine); nbytes[0] += b
ts = [threading.Thread(target=run) for _ in range(n)]
[t.start() for t in ts]; [t.join() for t in ts]
lat.sort(); q = lambda p: round(lat[min(len(lat)-1, int(p*len(lat)))]*1000, 2)
print(json.dumps({"label": label, "n": len(lat), "p50_ms": q(.5), "p90_ms": q(.9), "p99_ms": q(.99), "max_ms": round(lat[-1]*1000,2), "MBps": round(nbytes[0]/secs/1e6,1)}))
