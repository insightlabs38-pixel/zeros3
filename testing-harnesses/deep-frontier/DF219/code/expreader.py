"""An independent reader of a restored capsule (experiment.json and a directory per member), without zeros3.

expreader.py DIR [EPOCH...]
Tensors are loaded by PyTorch (torch.distributed.checkpoint for .metadata, safetensors otherwise) and hashed in
row-major order; samples are cut from the shards by Python's tarfile as WebDataset groups them, the order of an epoch is
SplitMix64 with Fisher and Yates as section 16zj5 states it; arrays are read by zarr-python. Everything is compared
with the record; prints the first samples of each epoch named."""
import hashlib, json, os, sys, tarfile
import numpy as np, torch, zarr
import torch.distributed.checkpoint as dcp
from safetensors import safe_open

M = (1 << 64) - 1
G = 0x9E3779B97F4A7C15

def goq(s):  # Go's %q of a plain string
    out = '"'
    for ch in s:
        if ch in '"\\':
            out += "\\" + ch
        elif 32 <= ord(ch) < 127:
            out += ch
        else:
            raise ValueError("a name this reader does not quote")
    return out + '"'

def order(n, seed, epoch):
    p = list(range(n))
    if seed is None:
        return p
    x = (seed + epoch * G) & M
    for i in range(n - 1, 0, -1):
        x = (x + G) & M
        z = x
        z = ((z ^ (z >> 30)) * 0xBF58476D1CE4E5B9) & M
        z = ((z ^ (z >> 27)) * 0x94D049BB133111EB) & M
        z ^= z >> 31
        j = z % (i + 1)
        p[i], p[j] = p[j], p[i]
    return p

def tensors(d):
    out = {}
    if os.path.exists(f"{d}/.metadata"):
        md = dcp.FileSystemReader(d).read_metadata()
        sd = {k: torch.empty(v.size, dtype=v.properties.dtype) for k, v in md.state_dict_metadata.items()}
        dcp.load(sd, storage_reader=dcp.FileSystemReader(d), no_dist=True)
        out = sd
    else:
        for f in sorted(os.listdir(d)):
            if f.endswith(".safetensors"):
                with safe_open(f"{d}/{f}", "pt") as h:
                    for k in h.keys():
                        out[k] = h.get_tensor(k)
    return {k: hashlib.sha256(v.contiguous().view(-1).view(torch.uint8).numpy().tobytes()).hexdigest() for k, v in out.items()}

def samples(d, role):
    names = [l.strip() for l in open(f"{d}/{role['order']}") if l.strip() and not l.startswith("#")] if role.get("order") else None
    out = []
    for name in names:
        raw = open(f"{d}/{name}", "rb").read()
        with tarfile.open(f"{d}/{name}") as t:
            cur = None
            for m in t.getmembers():
                if not m.isreg():
                    continue
                dr, base = os.path.split(m.name)
                key = (dr + "/" if dr else "") + base.split(".", 1)[0]
                end = min(len(raw), (m.offset_data + m.size + 511) // 512 * 512)
                if cur and cur[1] == key:
                    cur[3] = end - cur[2]
                else:
                    cur and out.append(cur)
                    cur = [name, key, m.offset, end - m.offset]
            cur and out.append(cur)
    return [(s, k, o, n, hashlib.sha256(raw_of(d, s, o, n)).hexdigest()) for s, k, o, n in out]

_cache = {}
def raw_of(d, s, o, n):
    if s not in _cache:
        _cache.clear(); _cache[s] = open(f"{d}/{s}", "rb").read()
    return _cache[s][o:o + n]

def line(x):
    return f"{goq(x[0])}\t{goq(x[1])}\t{x[2]}\t{x[3]}\t{x[4]}\n"

top = sys.argv[1]
epochs = [int(e) for e in sys.argv[2:]] or [0]
rec = json.load(open(f"{top}/experiment.json"))
roles = {r["member"]: r for r in rec["roles"]}
ok = True
for p in rec["parts"]:
    d = f"{top}/{p['member']}"
    if p["role"] == "checkpoint":
        got = tensors(d)
        want = {t["name"]: t["sha256"] for t in p["checkpoint"]["tensors"]}
        same = got == want
        print(p["member"], "checkpoint:", len(got), "tensors by PyTorch,", "all equal" if same else "DIFFER")
    elif p["role"] == "corpus":
        l = samples(d, roles[p["member"]])
        mem = hashlib.sha256("".join(map(line, l)).encode()).hexdigest()
        seed = roles[p["member"]].get("seed")
        seq = hashlib.sha256("".join(line(l[i]) for i in order(len(l), seed, 0)).encode()).hexdigest()
        same = mem == p["corpus"]["membership"] and seq == p["corpus"]["sequence"]
        print(p["member"], "corpus:", len(l), "samples by tarfile,", "membership and sequence equal" if same else "DIFFER")
        for e in epochs:
            o = order(len(l), seed, e)
            print(f"  epoch {e}:", [f"{l[i][0].split('/')[-1]}:{l[i][1]}" for i in o[:3]])
    elif p["role"] == "array":
        same = True
        for a in p["arrays"]:
            z = zarr.open_array(f"{d}/{a['path']}", mode="r")
            v = z[:]
            same &= list(z.shape) == a["shape"] and str(v.dtype) in (a["dtype"], np.dtype(a["dtype"]).name if a["dtype"].startswith(("<", ">", "|")) else a["dtype"])
            if a.get("elements_sha256"):
                same &= hashlib.sha256(np.ascontiguousarray(v).astype(v.dtype.newbyteorder("<")).tobytes()).hexdigest() == a["elements_sha256"]
        print(p["member"], "arrays:", len(p["arrays"]), "read by zarr-python, shapes, types and elements (where recorded)", "equal" if same else "DIFFER")
    else:
        same = True
    ok &= same
sys.exit(0 if ok else 1)
