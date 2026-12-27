"""controls.py ZEROS3 WORK: hard controls for the corpus, made here and owned: many small files (files mode, a sample of two parts each),
tiny lines (one sample a 9-byte line), random bytes that are no tar (one big file as one sample), and a tar of large members.
Each is built, read for one epoch through the stream, verified, then changed in one place and built again from its base. Prints JSON lines."""
import json, os, random, shutil, subprocess, sys, tarfile, io, time, uuid
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from lab import *
Z, W = sys.argv[1:3]
shutil.rmtree(W, ignore_errors=True); os.makedirs(W)
here = os.path.dirname(os.path.abspath(__file__))
S = Server(Z, W + "/s", 19420)
out = lambda **x: print(json.dumps(x), flush=True)
S.s3.create_bucket(Bucket="lake")
rng = random.Random(218)
def put(k, b): S.s3.put_object(Bucket="lake", Key=k, Body=b)
def big_tar(n, size):
    b = io.BytesIO(); w = tarfile.open(fileobj=b, mode="w", format=tarfile.USTAR_FORMAT)
    for i in range(n):
        for ext, sz in (("bin", size), ("cls", 2)):
            m = tarfile.TarInfo(f"s{i:05d}.{ext}"); m.size = sz; w.addfile(m, io.BytesIO(rng.randbytes(sz)))
    w.close(); return b.getvalue()
kinds = {
    "small files": ("files", lambda: [put(f"small/d{i % 50:02d}/f{i:05d}.{e}", rng.randbytes(64) if e == "bin" else b"%d" % i) for i in range(3000) for e in ("bin", "txt")]),
    "tiny lines": ("lines", lambda: put("tiny/l.txt", b"".join(b"%08d\n" % i for i in range(1_000_000)))),
    "random bytes": ("files", lambda: put("noise/n.bin", rng.randbytes(256 << 20))),
    "large members": ("tar", lambda: put("large/a.tar", big_tar(16, 16 << 20))),
}
change = {"small files": lambda: put("small/d07/f00007.bin", b"changed"), "tiny lines": lambda: put("tiny/l.txt", b"".join(b"%08d\n" % i for i in range(1_000_000) if i != 500_000)),
          "random bytes": lambda: put("noise/n.bin", rng.randbytes(256 << 20)), "large members": lambda: put("large/b.tar", big_tar(1, 1 << 20))}
for name, (mode, make) in kinds.items():
    pre = {"small files": "small", "tiny lines": "tiny", "random bytes": "noise", "large members": "large"}[name]
    t = time.perf_counter(); make(); upload = time.perf_counter() - t
    ser = json.loads(S.cmd("capture", "create", "-name", pre, f"d=s3://lake/{pre}"))["series"]
    tree = str(uuid.uuid4())
    c = S.cpu(); t = time.perf_counter()
    b = json.loads(S.cmd("corpus", "build", "-create", "-samples", mode, tree, f"capture:{ser}@1"))
    out(what="build", kind=name, s=round(time.perf_counter() - t, 2), server_cpu_s=round(S.cpu() - c, 2), upload_s=round(upload, 1), samples=b["samples"], items=b["items"],
        bytes_indexed=b["bytes_indexed"], index_bytes=b["index_bytes"], pages=b["pages"])
    for q in ("", "&shuffle=global&seed=c&epoch=1"):
        c = S.cpu()
        r = subprocess.run([sys.executable, here + "/consume.py", "wds-corpus", json.dumps({"url": S.url, "query": f"tree={tree}{q}"})], capture_output=True, text=True)
        if r.returncode: raise RuntimeError(r.stderr[-2000:])
        x = json.loads(r.stdout.strip().split("\n")[-1]); out(what="epoch", kind=name, plan=q or "none", server_cpu_s=round(S.cpu() - c, 2), server_rss_mb=S.rss(), **x)
    t = time.perf_counter(); v = json.loads(S.cmd("corpus", "verify", tree)); out(what="verify", kind=name, s=round(time.perf_counter() - t, 2), ok=v["ok"])
    change[name](); S.cmd("capture", "take", ser)
    c = S.cpu(); t = time.perf_counter(); b = json.loads(S.cmd("corpus", "build", tree, f"capture:{ser}@2"))
    out(what="build 2", kind=name, s=round(time.perf_counter() - t, 2), server_cpu_s=round(S.cpu() - c, 2), compared=b["compared"], items_indexed=b["items_indexed"],
        bytes_indexed=b["bytes_indexed"], pages_read=b["pages_read"], pages_written=b["pages_written"], pages_kept=b["pages_kept"], added=b["samples_added"], removed=b["samples_removed"])
S.stop()
