"""Write N deterministic object bodies (half random, half repetitive text)
and an oracle "key sha256" file. Usage: gen_bodies.py OUTDIR N SIZE SEED"""
import hashlib, os, random, sys
out, n, size, seed = sys.argv[1], int(sys.argv[2]), int(sys.argv[3]), int(sys.argv[4])
os.makedirs(out, exist_ok=True)
rng = random.Random(seed)
with open(os.path.join(out, "oracle.txt"), "w") as o:
    for i in range(n):
        half = size // 2
        text = ("obj %d line %%d: lorem ipsum dolor sit amet\n" % i)
        t = "".join(text % k for k in range(size // len(text) + 2)).encode()[:size - half]
        body = rng.randbytes(half) + t
        key = "k%03d" % i
        with open(os.path.join(out, key), "wb") as f:
            f.write(body)
        o.write("%s %s\n" % (key, hashlib.sha256(body).hexdigest()))
