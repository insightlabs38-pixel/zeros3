#!/usr/bin/env python3
"""kill.py ZEROS3 WORK [ROUNDS] [PIN]: SIGKILL of a real server at a random moment of a commit or a discard of 600 objects; what is found is the state before or
after, the record says which, and the same command finishes. With PIN, an older build serves and collects the store in between."""
import atexit, json, os, random, shutil, signal, subprocess, sys, time, http.client
import boto3
from botocore.config import Config

BIN, WORK = sys.argv[1:3]
ROUNDS, PIN = int(sys.argv[3]) if len(sys.argv) > 3 else 40, sys.argv[4] if len(sys.argv) > 4 else None
KEYS, PORT = ["-access-key", "lab", "-secret-key", "labsecret"], 19207
EP = f"http://127.0.0.1:{PORT}"
random.seed(206)
shutil.rmtree(WORK, ignore_errors=True)
store = WORK + "/store"


def serve(b=BIN):
    p = subprocess.Popen([b, "serve", "-store", store, "-addr", f"127.0.0.1:{PORT}", *KEYS], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    atexit.register(p.kill)  # or the next run talks to it
    for _ in range(1000):
        if p.poll() is not None:
            sys.exit("the server did not start: is the port taken?")
        try:
            c = http.client.HTTPConnection("127.0.0.1", PORT, timeout=1)
            c.request("GET", "/")
            c.getresponse().read()
            return p
        except OSError:
            time.sleep(0.005)
    sys.exit("no server")


def stage(*a, ok=True):
    r = subprocess.run([BIN, "stage", a[0], "-endpoint", EP, *KEYS, *a[1:]], capture_output=True, text=True)
    if ok and r.returncode:
        sys.exit(f"{a}: {r.stdout[-700:]} {r.stderr}")
    return r


s3 = boto3.client("s3", endpoint_url=EP, aws_access_key_id="lab", aws_secret_access_key="labsecret", region_name="us-east-1", config=Config(retries={"max_attempts": 5}))


def live():
    r = s3.list_objects_v2(Bucket="b")
    return {o["Key"]: o["ETag"] for o in r.get("Contents", [])}


def tree(n):
    d = f"{WORK}/t{n % 2}"
    shutil.rmtree(d, ignore_errors=True)
    os.makedirs(d)
    for i in range(600):
        if (i + n) % 50:
            open(f"{d}/{i}", "w").write(f"{i} of {n}")
    return d


p = serve()
s3.create_bucket(Bucket="b")
count = {"before": 0, "after": 0, "discarded": 0}
for n in range(ROUNDS):
    old = live()
    sid = stage("create", "s3://b").stdout.strip()
    stage("put", "-mirror", sid, tree(n), "s3://b")
    if n == 0:
        s3.upload_file(BIN, "stage-" + sid, "b/multipart")  # boto3 in parts of 8 MB
    op = "discard" if n % 5 == 4 else "commit"
    c = subprocess.Popen([BIN, "stage", op, "-endpoint", EP, *KEYS, sid], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    time.sleep(random.uniform(0.002, 0.045))
    p.send_signal(signal.SIGKILL)
    c.kill()
    p.wait(), c.wait()
    if PIN and n % 4 == 0:
        p = serve(PIN)
        between = live()
        p.terminate()
        p.wait()
        subprocess.run([PIN, "gc", "-store", store, "-apply"], check=True, capture_output=True)
    p = serve()
    got = live()
    if op == "commit":
        r = json.loads(stage("show", sid).stdout)
        if (r["state"] == "committed") == (got == old):
            sys.exit(f"round {n}: {r['state']}, but the names are {'old' if got == old else 'new'}")
        count["before" if got == old else "after"] += 1
        stage("commit", sid)
        want = 588 + (n == 0)
        got = live()
        if got == old or len(got) != want:
            sys.exit(f"round {n}: {len(got)} names")
        for k in random.sample(sorted(got), 3):
            b = s3.get_object(Bucket="b", Key=k)["Body"].read()
            if k != "multipart" and b != f"{k} of {n}".encode():
                sys.exit(f"round {n}: {k} is {b!r}")
        stage("discard", sid)
    else:
        if got != old:
            sys.exit(f"round {n}: a discard changed the names")
        stage("discard", sid, ok=False)
        count["discarded"] += 1
    if stage("list").stdout.count('"id"') or [b["Name"] for b in s3.list_buckets()["Buckets"]] != ["b"]:
        sys.exit(f"round {n}: something is left")
p.terminate()
p.wait()
r = subprocess.run([BIN, "verify", "-store", store], capture_output=True, text=True)
print(json.dumps({"rounds": ROUNDS, **count, "verify": r.returncode, "older build in between": bool(PIN)}))
