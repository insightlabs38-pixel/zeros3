"""DF51 development panel (local inputs only; development, not holdout).
usage: python3 -I mkdev51.py OUT GOROOT"""
import hashlib, json, random, sys
from pathlib import Path
OUT, GOROOT = Path(sys.argv[1]), Path(sys.argv[2])
rows = []
def put(fam, name, data):
    d = OUT / fam / name; d.parent.mkdir(parents=True, exist_ok=True); d.write_bytes(data)
    rows.append((fam, "dev", "C", name, len(data), hashlib.sha256(data).hexdigest()))
for p in sorted((GOROOT / "src/net").rglob("*")):
    if p.is_file(): put("D51-gnet", "net/" + str(p.relative_to(GOROOT / "src/net")), p.read_bytes())
for p in sorted((GOROOT / "pkg/tool/linux_amd64").iterdir())[:6]:
    put("D51-tool", "tool/" + p.name, p.read_bytes())
r = random.Random(51)
for i in range(120):
    L = []
    for j in range(r.randint(200, 900)):
        L.append(json.dumps({"ts": 1700000000 + i * 10000 + j, "lvl": r.choice(["info", "warn", "error"]), "svc": r.choice(["auth", "db", "api", "cache", "queue"]),
                             "msg": r.choice(["request served", "cache miss", "retry", "timeout talking to upstream", "slow query"]), "id": r.getrandbits(40), "lat_ms": round(r.random() * 300, 2)}))
    put("D51-logs", f"logs/{i:03d}.jsonl", ("\n".join(L) + "\n").encode())
with open(OUT / "manifest-dev51.tsv", "w") as f:
    f.write("family\tsplit\tkind\tname\tsize\tsha256\n")
    for x in rows: f.write("\t".join(map(str, x)) + "\n")
fam = {}
for x in rows: fam.setdefault(x[0], [0, 0]); fam[x[0]][0] += 1; fam[x[0]][1] += x[4]
for k, (n, b) in fam.items(): print(f"{k}\t{n} objects\t{b} B")
