#!/usr/bin/env python3
"""F44 storage layouts: exact, reversible serializations of captured KV state (stored subjects).

From a capture dir and its workload spec, for one variant (indep: every request prefilled on its own;
reuse: child = parent's stored prefix rows + rows computed on top, what a prefix-caching producer holds):
  hf    one object per request: the captured safetensors file (layer-major [kvH,T,D] per layer and K/V)
  tok   one object per request: safetensors with one tensor kv[T, L, 2, kvH, D] (token-major; a token prefix is a
        byte prefix after the header)
  c256  LMCache-style objects: one per 256-token chunk, raw bytes [2, L, n, kvH*D] (no header), key
        model@rank@group@chain where chain = sha256(parent chain || chunk token ids) (sha256 instead of blake3)
  b16   vLLM-style blocks: one object per 16 tokens, raw [L, 2, 16, kvH, D], same chained key
Every request is reassembled from each layout and compared byte for byte with the hf tensors (oracle).
A chunk/block key already written is not written again (cache semantics); a key reached with different bytes
is counted as an identity conflict (same tokens, different producer arithmetic).
Writes <out>/<layout>-<variant>/manifest.json: [{"key","file","size","sha256","rid","tokens"}].
"""
import argparse, hashlib, json, os, struct
import numpy as np


def load(path):
    b = open(path, "rb").read()
    n = int.from_bytes(b[:8], "little")
    hdr = json.loads(b[8:8 + n])
    out = {}
    for k, v in hdr.items():
        if k == "__metadata__":
            continue
        s, e = v["data_offsets"]
        w = {"F32": 4, "BF16": 2, "F16": 2}[v["dtype"]]
        out[k] = (np.frombuffer(b, dtype={4: "<u4", 2: "<u2"}[w], count=(e - s) // w, offset=8 + n + s).reshape(v["shape"]), v["dtype"])
    return out


def st_bytes(name, arr, dtype):  # minimal deterministic safetensors writer (one tensor)
    hdr = json.dumps({name: {"dtype": dtype, "shape": list(arr.shape), "data_offsets": [0, arr.nbytes]}}, separators=(",", ":")).encode()
    hdr += b" " * ((8 - len(hdr) % 8) % 8)
    return struct.pack("<Q", len(hdr)) + hdr + arr.tobytes()


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--caps", required=True)
    ap.add_argument("--spec", required=True)
    ap.add_argument("--variant", choices=["indep", "reuse"], required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--layouts", default="hf,tok,c256,b16")
    ap.add_argument("--model-tag", required=True)
    a = ap.parse_args()
    reqs = json.load(open(a.spec))["requests"]
    lays = a.layouts.split(",")
    man = {l: [] for l in lays}
    seen = {l: {} for l in lays}
    conflicts = {l: 0 for l in lays}
    for l in lays:
        os.makedirs(os.path.join(a.out, f"{l}-{a.variant}"), exist_ok=True)

    def put(l, key, data, rid, tokens):
        h = hashlib.sha256(data).hexdigest()
        if key in seen[l]:
            if seen[l][key] != h:
                conflicts[l] += 1
            return
        seen[l][key] = h
        fn = hashlib.sha256(key.encode()).hexdigest()[:24]
        open(os.path.join(a.out, f"{l}-{a.variant}", fn), "wb").write(data)
        man[l].append({"key": key, "file": fn, "size": len(data), "sha256": h, "rid": rid, "tokens": tokens})

    for r in reqs:
        rid = r["rid"]
        path = os.path.join(a.caps, rid + (".reuse.safetensors" if a.variant == "reuse" and r["parent"] else ".safetensors"))
        t = load(path)
        L = len(t) // 2
        dt = t["l00.k"][1]
        kvH, T, D = t["l00.k"][0].shape
        st = np.stack([np.stack([t[f"l{i:02d}.k"][0], t[f"l{i:02d}.v"][0]]) for i in range(L)])  # [L,2,kvH,T,D]
        ids = r["ids"]
        assert len(ids) == T
        if "hf" in lays:
            put("hf", f"{a.model_tag}/{a.variant}/{rid}", open(path, "rb").read(), rid, T)
        if "tok" in lays:
            tm = np.ascontiguousarray(st.transpose(3, 0, 1, 2, 4))  # [T,L,2,kvH,D]
            data = st_bytes("kv", tm, dt)
            assert np.array_equal(tm.transpose(1, 2, 3, 0, 4), st)
            put("tok", f"{a.model_tag}/{a.variant}/{rid}.tok", data, rid, T)
        for l, B in (("c256", 256), ("b16", 16)):
            if l not in lays:
                continue
            chain = b""
            back = []
            for s in range(0, T, B):
                n = min(B, T - s)
                chain = hashlib.sha256(chain + json.dumps(ids[s:s + n]).encode()).digest()
                blk = st[:, :, :, s:s + n, :]  # [L,2,kvH,n,D]
                if l == "c256":
                    arr = np.ascontiguousarray(blk.transpose(1, 0, 3, 2, 4)).reshape(2, L, n, kvH * D)  # KV_2LTD
                    inv = arr.reshape(2, L, n, kvH, D).transpose(1, 0, 3, 2, 4)
                else:
                    arr = np.ascontiguousarray(blk.transpose(0, 1, 3, 2, 4))  # [L,2,n,kvH,D]
                    inv = arr.transpose(0, 1, 3, 2, 4)
                back.append(inv)
                put(l, f"{a.model_tag}@1@0@{chain.hex()}" + ("" if n == B else f".part{n}"), arr.tobytes(), rid, n)
            assert np.array_equal(np.concatenate(back, axis=3), st)
    for l in lays:
        json.dump(man[l], open(os.path.join(a.out, f"{l}-{a.variant}", "manifest.json"), "w"))
        print(f"LAYOUT\t{l}-{a.variant}\tobjects={len(man[l])}\tbytes={sum(m['size'] for m in man[l])}\tkey_conflicts={conflicts[l]}")


if __name__ == "__main__":
    main()
