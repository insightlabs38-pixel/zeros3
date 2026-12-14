"""repair.py ZBIN STORE OUT: repair economics on real packs (post-freeze, small fixture).

STORE is an independent local store (a `backup restore -mode local` of a scored chain's b3,
so every pack is local). For every pack it measures the blast radius of losing it (copy of
the store without that pack, `verify -json`: distinct subjects reported), then compares
three protection schemes at about equal overhead under seeded fault injection:
  S1 per-pack XOR parity (existing `zeros3 pack-parity`, 8 x 1 MiB stripes, ~12.5 %),
  S2 cross-pack XOR parity groups (up to 8 packs, zero padded; this script),
  S3 selective replication of the highest-fanout packs up to S1's overhead bytes.
Faults: F1 k random 4 KiB sectors flipped in one pack (k = 1, 2, 4); F2 one whole pack lost
(every pack in turn). Every reconstruction is accepted only when SHA-256 of its body (all but the
64-byte footer) equals the pack id, as the engine defines it, and SHA-256 of the whole file
equals the hash taken from the verified store at setup (so the footer is checked too).
Fixture fix after the first run: that run compared SHA-256 of the whole file with the id,
which never matches, so every reconstruction was rejected; raw/repair-run1.txt keeps it. Writes OUT/repair.json and prints a summary."""
import hashlib, json, os, random, shutil, subprocess, sys, time

ZBIN, STORE, OUT = sys.argv[1:4]
os.makedirs(OUT, exist_ok=True)
rng = random.Random(33)
SECT = 4096

FOOTER = 64

def ident(data):
    """(body sha, whole-file sha) of pack bytes."""
    return hashlib.sha256(data[:-FOOTER]).hexdigest(), hashlib.sha256(data).hexdigest()

def sha(path):
    return ident(open(path, "rb").read())

def same(p, data):
    b, w = ident(data)
    return b == p["id"] and w == p["whole"]

packs = []
for d, _, fs in os.walk(STORE):
    for f in fs:
        if f.endswith(".pack"):
            p = os.path.join(d, f)
            packs.append({"path": p, "rel": os.path.relpath(p, STORE), "id": f[:-5], "size": os.path.getsize(p)})
packs.sort(key=lambda p: p["rel"])
for p in packs:
    body, p["whole"] = sha(p["path"])
    p["content_id_ok"] = body == p["id"]
total = sum(p["size"] for p in packs)
print(f"{len(packs)} packs, {total/1e6:.1f} MB; id = SHA-256(body) for {sum(p['content_id_ok'] for p in packs)}")

# blast radius: what verify reports when one pack is gone
def blast(p):
    tmp = os.path.join(OUT, "blast")
    shutil.rmtree(tmp, ignore_errors=True)
    subprocess.run(["cp", "-al", STORE, tmp], check=True)
    os.unlink(os.path.join(tmp, p["rel"]))
    t0 = time.time()
    r = subprocess.run([ZBIN, "verify", "-store", tmp, "-json"], capture_output=True, text=True)
    shutil.rmtree(tmp, ignore_errors=True)
    try:
        v = json.loads(r.stdout)
    except ValueError:
        return {"error": r.stderr[-300:]}
    subj = {i.get("subject") for i in (v.get("issues") or [])}
    return {"issues": len(v.get("issues") or []), "subjects": len(subj), "missing": v.get("missing"),
            "objects_checked": v.get("manifests_checked"), "verify_s": round(time.time() - t0, 2)}
for p in packs:
    p["blast"] = blast(p)

def flip(src, dst, k):
    shutil.copyfile(src, dst)
    n = os.path.getsize(dst) // SECT
    hit = rng.sample(range(max(n, 1)), min(k, max(n, 1)))
    with open(dst, "r+b") as f:
        for s in hit:
            f.seek(s * SECT)
            b = bytearray(f.read(SECT))
            b[rng.randrange(len(b))] ^= 0xFF
            f.seek(s * SECT)
            f.write(b)
    return hit

res = {"packs": [{k: v for k, v in p.items() if k != "path"} for p in packs], "total_bytes": total}

# S1 per-pack XOR (existing engine command)
s1_over, s1 = 0, {"F1": {}, "F2_recoverable": 0}
for p in packs:
    sc = os.path.join(OUT, p["id"][:12] + ".par")
    subprocess.run([ZBIN, "pack-parity", "create", "-pack", p["path"], "-sidecar", sc], check=True, capture_output=True)
    p["s1_sidecar"] = os.path.getsize(sc)
    s1_over += p["s1_sidecar"]
for k in (1, 2, 4):
    ok = tot = 0
    for trial in range(10):
        p = rng.choice(packs)
        sc = os.path.join(OUT, p["id"][:12] + ".par")
        bad, out = os.path.join(OUT, "bad.pack"), os.path.join(OUT, "rec.pack")
        for f in (out,):
            if os.path.exists(f):
                os.unlink(f)
        flip(p["path"], bad, k)
        r = subprocess.run([ZBIN, "pack-parity", "restore", "-pack", bad, "-sidecar", sc, "-out", out], capture_output=True, text=True)
        good = r.returncode == 0 and os.path.exists(out) and same(p, open(out, "rb").read())
        ok += good
        tot += 1
    s1["F1"][str(k)] = {"recovered": ok, "trials": tot}
s1["overhead_bytes"] = s1_over
res["S1_per_pack_xor"] = s1

# S2 cross-pack XOR groups of up to 8 (sorted by size to limit padding)
order = sorted(packs, key=lambda p: p["size"])
groups = [order[i:i + 8] for i in range(0, len(order), 8)]
s2_over, s2_f2, s2_read = 0, [], []
for g in groups:
    width = max(p["size"] for p in g)
    par = bytearray(width)
    for p in g:
        data = open(p["path"], "rb").read()
        for i in range(0, len(data), 1 << 16):  # XOR in 64 KiB slices
            a = int.from_bytes(par[i:i + len(data[i:i + (1 << 16)])], "little") ^ int.from_bytes(data[i:i + (1 << 16)], "little")
            par[i:i + len(data[i:i + (1 << 16)])] = a.to_bytes(len(data[i:i + (1 << 16)]), "little")
    s2_over += width
    for lost in g:  # F2: every member lost in turn
        if len(g) == 1:
            s2_f2.append(False)
            continue
        rec = bytearray(par)
        read = width
        for p in g:
            if p is lost:
                continue
            data = open(p["path"], "rb").read()
            read += len(data)
            for i in range(0, len(data), 1 << 16):
                seg = data[i:i + (1 << 16)]
                a = int.from_bytes(rec[i:i + len(seg)], "little") ^ int.from_bytes(seg, "little")
                rec[i:i + len(seg)] = a.to_bytes(len(seg), "little")
        good = same(lost, bytes(rec[:lost["size"]]))
        s2_f2.append(good)
        s2_read.append(read)
res["S2_cross_pack_xor"] = {"groups": [len(g) for g in groups], "overhead_bytes": s2_over,
                            "F2_recovered": sum(s2_f2), "F2_trials": len(s2_f2),
                            "repair_read_bytes_mean": (sum(s2_read) / len(s2_read)) if s2_read else 0,
                            "F1": "detected by SHA-256 mismatch, repaired as a lost member (same cost as F2)"}

# S3 selective replication at S1's overhead, highest blast radius first
budget, used, rep = s1_over, 0, set()
for p in sorted(packs, key=lambda p: -(p["blast"].get("subjects") or 0)):
    if used + p["size"] <= budget:
        rep.add(p["id"])
        used += p["size"]
cov_subj = sum((p["blast"].get("subjects") or 0) for p in packs if p["id"] in rep)
all_subj = sum((p["blast"].get("subjects") or 0) for p in packs)
s3_ok = 0
for p in packs:  # F2: lose each pack; recovered only from a replica that passes the identity check
    if p["id"] in rep:
        rp = os.path.join(OUT, "replica.pack")
        shutil.copyfile(p["path"], rp)
        s3_ok += same(p, open(rp, "rb").read())
        os.unlink(rp)
res["S3_selective_replica"] = {"budget_bytes": budget, "used_bytes": used, "replicated_packs": len(rep),
                               "F2_recovered": s3_ok, "F2_trials": len(packs),
                               "blast_subjects_covered": cov_subj, "blast_subjects_total": all_subj,
                               "repair_read_bytes_mean": (used / len(rep)) if rep else 0}
json.dump(res, open(os.path.join(OUT, "repair.json"), "w"), indent=1)
print(json.dumps({k: v for k, v in res.items() if k != "packs"}, indent=1))
for p in packs:
    print(p["id"][:12], p["size"], p["blast"], p.get("s1_sidecar"))
