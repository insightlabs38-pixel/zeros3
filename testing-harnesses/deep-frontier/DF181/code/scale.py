"""usage: scale.py PIN NEW WORKDIR N: a snapshot of N small objects, and the next one with 100 of them changed, to another server"""
from replica import *

pin, new, work, n = sys.argv[1], sys.argv[2], sys.argv[3], int(sys.argv[4])
shutil.rmtree(work, ignore_errors=True)
for i in range(n):
    if i % 1000 == 0:
        os.makedirs(f"{work}/src/{i // 1000:04}")
    with open(f"{work}/src/{i // 1000:04}/object-{i:07}", "w") as f:
        f.write(f"{i}\n")
A = Server(new, work + "/a", 9502)
s3(A, "PUT", "/app")
cli(new, "sync", "-endpoint", A.url, work + "/src", "s3://app")
ids = [json.loads(cli(new, "snapshot", "create", "-endpoint", A.url, "-json", "s3://app")[0])["snapshot_id"]]
for i in range(0, n, n // 100):
    s3(A, "PUT", f"/app/{i // 1000:04}/object-{i:07}", b"changed")
ids.append(json.loads(cli(new, "snapshot", "create", "-endpoint", A.url, "-json", "s3://app")[0])["snapshot_id"])
A.stop()
for z, arm in ((pin, "pin"), (new, "new")):
    A, B = Server(z, work + "/a", 9502).count(), Server(z, f"{work}/{arm}", 9503).count()
    for k, i in enumerate(ids):
        out, m = cli(z, "transfer", "-from", A.via, "-to", B.via, "-snapshot", i, ok=False)
        t = total(A.stats(), B.stats())
        print(json.dumps(dict(objects=n, arm=arm, state=k + 1, exit=m["code"], says=m["err"][-160:], wall=m["wall"], source_peak_mib=round(A.peak()), replica_peak_mib=round(B.peak()), **t)), flush=True)
    A.stop(), B.stop()
if "-keep" not in sys.argv:
    shutil.rmtree(work)
