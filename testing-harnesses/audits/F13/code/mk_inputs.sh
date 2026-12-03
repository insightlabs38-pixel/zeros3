#!/bin/sh
# F13 P1 inputs. Usage: mk_inputs.sh <npm tarball dir> <zeros3.go at e8e86c5> <out dir>
# Authentic: caniuse-db 1.0.30001829 data.json and typescript 5.9.3 lib/typescript.js
# from npm tarballs (verify the registry's sha512 integrity first), the Go 1.27.0
# vet binary, the container's libpython3.13.so.1.0, zeros3.go itself, and a
# SQLite file built from data.json by mk_sqlite.py. Synthetic: a seeded access
# log (6 MiB) and seeded random bytes (2 MiB). raw/INPUTS.sha256 pins them all;
# the two system binaries are identified by hash only.
set -eu
npm=$1 src=$2 out=$3
mkdir -p "$out" && cd "$out"
python3 -I - "$npm" <<'PY'
import sys, tarfile
for t, m in [("caniuse-db-1.0.30001829.tgz", "package/data.json"), ("typescript-5.9.3.tgz", "package/lib/typescript.js")]:
    with tarfile.open(sys.argv[1] + "/" + t) as tf:
        open(t.split("-")[0] + "_" + m.split("/")[-1], "wb").write(tf.extractfile(tf.getmember(m)).read())
PY
cp "$(go env GOROOT)/pkg/tool/linux_amd64/vet" go1.27.0_vet.elf
cp /usr/lib/x86_64-linux-gnu/libpython3.13.so.1.0 libpython3.13.so
cp "$src" zeros3_e8e86c5.go
python3 -I - <<'PY'
import random
r = random.Random(20261203)
paths = ["/api/v1/objects", "/api/v1/buckets", "/healthz", "/metrics", "/api/v1/upload", "/static/app.js"]
ips = [f"10.{r.randrange(256)}.{r.randrange(256)}.{r.randrange(256)}" for _ in range(300)]
t, out, size = 1764748800, [], 0
while size < 6 * 1024 * 1024:
    t += r.randrange(0, 3)
    s = (f'{ips[r.randrange(300)]} - - [{t}] "{r.choice(["GET", "PUT", "HEAD", "DELETE"])} {r.choice(paths)}/'
         f'{r.randrange(100000):05d} HTTP/1.1" {r.choice([200, 200, 200, 204, 304, 404, 500])} {r.randrange(1, 200000)} '
         f'rt={r.random() * 0.5:.4f} req={r.getrandbits(64):016x}\n')
    out.append(s)
    size += len(s)
open("synthetic_access.log", "w").write("".join(out))
open("synthetic_random.bin", "wb").write(r.randbytes(2 * 1024 * 1024))
PY
sha256sum *
