#!/usr/bin/env python3
"""life.py SET PORT [RAW]: releases of one image pushed one at a time, and pulled by docker over a modeled link.

Arms: inc, the CNCF distribution registry keeping its blobs in the pin's store over S3; new, `zeros3 oci serve` on this build.
Pulls (LINKS, "MBIT/RTTMS,..."): inc; exact, original digests through a registry on the pulling host with a cache of its own; plain, derived
manifests through another such host. Before each timed pull docker holds the release before and nothing else.
Needs $S with z-pin, z, gobin/{registry,crane}, relay.bin, img/SET.tags and img/SET.t (split.py), and dockerd at $DOCKER_HOST. JSON lines on stdout."""
import json, os, subprocess, sys, time, shutil, urllib.request
S = os.environ["S"]; setname, P = sys.argv[1], int(sys.argv[2]); RAW = sys.argv[3] if len(sys.argv) > 3 else "1"
LINKS = [tuple(map(int, x.split("/"))) for x in os.environ.get("LINKS", "100/20,1000/2").split(",") if x]
os.chdir(S); env = dict(os.environ, AWS_ACCESS_KEY_ID="lab", AWS_SECRET_ACCESS_KEY="labsecret", OTEL_TRACES_EXPORTER="none")
base = f"{S}/st/{setname}-{RAW}"; shutil.rmtree(base, ignore_errors=True); os.makedirs(base); procs = {}
tags = open(f"img/{setname}.tags").read().split()

def start(name, *cmd):
    procs[name] = subprocess.Popen(cmd, env=env, stdout=open(f"{base}/{name}.log", "ab"), stderr=subprocess.STDOUT, start_new_session=True)
def wait(url):
    for _ in range(100):
        try: urllib.request.urlopen(url, timeout=1); return
        except urllib.error.HTTPError: return
        except Exception: time.sleep(.05)
    raise SystemExit("no answer from " + url)
def cpu(*names):
    t = 0
    for n in names:
        f = open(f"/proc/{procs[n].pid}/stat").read().rsplit(")", 1)[1].split(); t += int(f[11]) + int(f[12])
    return t / 100
def run(*cmd, **kw):
    t = time.time(); r = subprocess.run(cmd, env=env, capture_output=True, text=True, **kw)
    if r.returncode: raise SystemExit(" ".join(cmd) + ": " + r.stderr + r.stdout)
    return time.time() - t, r.stdout
def out(**kw): print(json.dumps(dict(set=setname, raw=RAW, **kw)), flush=True)
def du(d): return int(run("du", "-s", "--block-size=1000", d)[1].split()[0]) / 1000
def maint(port):
    last = None
    for _ in range(12):
        r = json.loads(run("curl", "-s", "-X", "POST", "--aws-sigv4", "aws:amz:us-east-1:s3", "-u", "lab:labsecret", f"http://127.0.0.1:{port}/_zeros3/v1/maintenance")[1])
        time.sleep(.3); n = du(f"{base}/{'pin' if port == P else 'new'}")
        if n == last: return
        last = n

for n, b, port in (("pin", "./z-pin", P), ("new", "./z", P + 1)):
    start(n, b, "serve", "-store", f"{base}/{n}", "-addr", f"127.0.0.1:{port}", "-maintenance", "all", "-maintenance-interval", "1h"); wait(f"http://127.0.0.1:{port}/")
run("curl", "-s", "-X", "PUT", "--aws-sigv4", "aws:amz:us-east-1:s3", "-u", "lab:labsecret", f"http://127.0.0.1:{P}/reg")
open(f"{base}/reg.yml", "w").write(f"""version: 0.1
storage:
  s3: {{accesskey: lab, secretkey: labsecret, region: us-east-1, regionendpoint: "http://127.0.0.1:{P}", forcepathstyle: true, bucket: reg, secure: false}}
  redirect: {{disable: true}}
http: {{addr: "127.0.0.1:{P+2}"}}
log: {{level: error}}
""")
start("reg", "gobin/registry", "serve", f"{base}/reg.yml")
tree = run("./z", "oci", "create", "-endpoint", f"http://127.0.0.1:{P+1}")[1].strip(); open(f"{base}/tree", "w").write(tree)
start("oci", "./z", "oci", "serve", "-endpoint", f"http://127.0.0.1:{P+1}", "-tree", tree, "-dir", f"{base}/ocidir", "-cache-mib", "0", "-raw-releases", RAW, "-listen", f"127.0.0.1:{P+3}")
for x in (P+2, P+3): wait(f"http://127.0.0.1:{x}/v2/")

for i, t in enumerate(tags):
    size = sum(l["size"] for l in json.load(open(f"img/{setname}.t/{t}/blobs/sha256/" + json.load(open(f"img/{setname}.t/{t}/index.json"))["manifests"][0]["digest"][7:]))["layers"]) / 1e6
    for arm, reg, ps in (("inc", P+2, ("pin", "reg")), ("new", P+3, ("new", "oci"))):
        c0 = cpu(*ps); wall, _ = run("gobin/crane", "push", "--insecure", f"img/{setname}.t/{t}", f"127.0.0.1:{reg}/{setname}:{t}"); done = time.time(); last, still = cpu(*ps), 0
        while still < 8: # until nothing works any more: layers are converted after the push
            time.sleep(.25); c = cpu(*ps); still = still + 1 if c - last < .02 else 0; last = c
        after = time.time() - done - 2; maint(P if arm == "inc" else P + 1)
        out(what="push", arm=arm, tag=t, image_mb=round(size, 1), push_s=round(wall, 2), after_s=round(max(after, 0), 1), cpu_s=round(cpu(*ps) - c0, 1), store_mb=round(du(f"{base}/{'pin' if arm == 'inc' else 'new'}"), 1))
D = ["docker"]
for li, (mbit, rtt) in enumerate(LINKS):
    q = P + 10 + 10 * li
    start(f"r1{li}", "./relay.bin", f"127.0.0.1:{q}", f"127.0.0.1:{P+2}", f"127.0.0.1:{q+1}", str(mbit), str(rtt // 2))
    start(f"r2{li}", "./relay.bin", f"127.0.0.1:{q+2}", f"127.0.0.1:{P+1}", f"127.0.0.1:{q+3}", str(mbit), str(rtt // 2)); time.sleep(.3)
    lanes = {"inc": (q, q + 1, "", None)}
    for k, (lane, pre) in enumerate((("exact", ""), ("plain", "plain/"))):
        start(f"{lane}{li}", "./z", "oci", "serve", "-readonly", "-v", "-endpoint", f"http://127.0.0.1:{q+2}", "-tree", tree, "-dir", f"{base}/{lane}{li}", "-listen", f"127.0.0.1:{q+4+k}")
        wait(f"http://127.0.0.1:{q+4+k}/v2/"); lanes[lane] = (q + 4 + k, q + 3, pre, f"{lane}{li}")
    for i in ([0] if li == 0 else []) + list(range(max(1, len(tags) - 2), len(tags))):
        for lane in (list(lanes) if i % 2 else list(lanes)[::-1]):
            port, ctl, pre, proc = lanes[lane]
            ids = run(*D, "images", "-q")[1].split()
            if ids: run(*D, "rmi", "-f", *set(ids))
            if i: run(*D, "pull", "-q", f"127.0.0.1:{port}/{pre}{setname}:{tags[i-1]}")
            urllib.request.urlopen(f"http://127.0.0.1:{ctl}/reset").read(); c0 = cpu(proc) if proc else 0
            wall, _ = run(*D, "pull", "-q", f"127.0.0.1:{port}/{pre}{setname}:{tags[i]}")
            down = int(urllib.request.urlopen(f"http://127.0.0.1:{ctl}/count").read().split()[0]) / 1e6
            iid = run(*D, "images", "--no-trunc", "--format", "{{.ID}} {{.Digest}}", f"127.0.0.1:{port}/{pre}{setname}:{tags[i]}")[1].split()
            out(what="pull", arm=lane, link=f"{mbit}/{rtt}", tag=tags[i], held=tags[i-1] if i else None, wall_s=round(wall, 2), link_mb=round(down, 2), host_cpu_s=round(cpu(proc) - c0, 1) if proc else 0, image_id=iid[0][7:19], digest=iid[1][7:19] if len(iid) > 1 else None)
for p in reversed(list(procs.values())): p.terminate(); p.wait()
