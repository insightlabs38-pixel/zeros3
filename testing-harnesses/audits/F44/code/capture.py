#!/usr/bin/env python3
"""F44 KV capture: genuine prefill/decode KV state from a pinned small model on CPU.

Trusted path only: transformers model classes from the installed package, local inert safetensors weights
(local_files_only, use_safetensors, trust_remote_code=False); nothing is unpickled or downloaded here.
Output per request: <out>/<rid>.safetensors with tensors l{L:02d}.k / l{L:02d}.v of shape [kv_heads, T, head_dim]
in the inference dtype (layer-major, the transformers DynamicCache layout for batch 1), and meta.json.

Determinism probes (exact byte comparisons, no tolerance):
  repeat       same request twice
  threads1     same request with torch.set_num_threads(1)
  inc          multi-turn: parent cache (round-tripped through its stored bytes) + new tokens vs full prefill
  decode       prefix prefill + greedy decode one token at a time vs full prefill of prefix+generated
  batch2       two requests in one right-padded batch vs alone
  cont         (all requests with a parent) <rid>.reuse.safetensors = parent's stored prefix rows + suffix
               computed on top of them; continuation check: greedy 16 tokens from fresh full prefill vs from the stored parent prefix cache
"""
import argparse, hashlib, json, os, resource, sys, time

import torch
from safetensors.torch import save_file, load_file
from transformers import AutoModelForCausalLM, DynamicCache

DT = {"fp32": torch.float32, "bf16": torch.bfloat16, "fp16": torch.float16}


def cpu():
    r = resource.getrusage(resource.RUSAGE_SELF)
    return r.ru_utime + r.ru_stime


def kv_of(cache):
    if hasattr(cache, "layers"):
        return [(l.keys, l.values) for l in cache.layers]
    return [(cache.key_cache[i], cache.value_cache[i]) for i in range(len(cache.key_cache))]


def to_tensors(cache, b=0, t=None):
    out = {}
    for i, (k, v) in enumerate(kv_of(cache)):
        k, v = k[b], v[b]
        if t is not None:
            k, v = k[:, :t], v[:, :t]
        out[f"l{i:02d}.k"] = k.contiguous().clone()
        out[f"l{i:02d}.v"] = v.contiguous().clone()
    return out


def cache_from(tensors):
    c = DynamicCache()
    n = len(tensors) // 2
    for i in range(n):
        c.update(tensors[f"l{i:02d}.k"].unsqueeze(0), tensors[f"l{i:02d}.v"].unsqueeze(0), i)
    return c


def raw(tensors):
    return b"".join(tensors[k].view(torch.uint8).numpy().tobytes() if tensors[k].dtype == torch.bfloat16
                    else tensors[k].numpy().tobytes() for k in sorted(tensors))


def tbytes(t):
    return t.contiguous().view(torch.uint8).numpy().tobytes()


def rows_equal(a, b, t0, t1):
    """per layer: are token rows [t0,t1) byte-identical between two tensor dicts"""
    bad = 0
    for k in a:
        if not torch.equal(a[k][:, t0:t1].contiguous().view(torch.uint8), b[k][:, t0:t1].contiguous().view(torch.uint8)):
            bad += 1
    return bad


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--model", required=True)
    ap.add_argument("--dtype", default="fp32")
    ap.add_argument("--spec", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--threads", type=int, default=4)
    ap.add_argument("--only", default="")
    ap.add_argument("--probes", default="repeat,threads1,inc,decode,batch2,cont")
    a = ap.parse_args()
    torch.set_num_threads(a.threads)
    os.makedirs(a.out, exist_ok=True)
    m = AutoModelForCausalLM.from_pretrained(a.model, local_files_only=True, use_safetensors=True, trust_remote_code=False,
                                             dtype=DT[a.dtype], attn_implementation="sdpa").eval()
    spec = json.load(open(a.spec))
    reqs = {r["rid"]: r for r in spec["requests"]}
    probes = set(a.probes.split(","))
    meta = {"model": a.model, "dtype": a.dtype, "threads": a.threads, "torch": torch.__version__,
            "transformers": sys.modules["transformers"].__version__, "attn": m.config._attn_implementation,
            "config": m.config.to_dict(), "requests": {}, "probes": {}}

    def prefill(ids, past=None, start=0):
        x = torch.tensor([ids])
        pos = torch.arange(start, start + len(ids)).unsqueeze(0)
        with torch.no_grad():
            c0, w0 = cpu(), time.perf_counter()
            o = m(input_ids=x, past_key_values=past if past is not None else DynamicCache(), use_cache=True, position_ids=pos)
            return o, time.perf_counter() - w0, cpu() - c0

    def greedy(past, last_logits, start, n):
        toks, lg = [], []
        nxt = int(last_logits.argmax())
        for i in range(n):
            toks.append(nxt)
            o, _, _ = prefill([nxt], past, start + i)
            past = o.past_key_values
            lg.append(o.logits[0, -1].float())
            nxt = int(o.logits[0, -1].argmax())
        return toks, past, torch.stack(lg)

    for rid, r in reqs.items():
        if a.only and r["family"] not in a.only.split(","):
            continue
        ids = r["ids"]
        o, wall, c = prefill(ids)
        ten = to_tensors(o.past_key_values)
        save_file(ten, os.path.join(a.out, rid + ".safetensors"))
        st = os.path.getsize(os.path.join(a.out, rid + ".safetensors"))
        payload = sum(t.numel() * t.element_size() for t in ten.values())
        rm = {"tokens": len(ids), "family": r["family"], "parent": r["parent"], "prefill_wall_s": wall, "prefill_cpu_s": c,
              "file_bytes": st, "payload_bytes": payload, "shape_l0k": list(ten["l00.k"].shape),
              "sha256": hashlib.sha256(open(os.path.join(a.out, rid + ".safetensors"), "rb").read()).hexdigest(),
              "ids_sha256": hashlib.sha256(json.dumps(ids).encode()).hexdigest()}
        meta["requests"][rid] = rm
        pr = {}
        if "repeat" in probes and rid in ("sys.q0", "disj.0"):
            o2, _, _ = prefill(ids)
            pr["repeat_bad_tensors"] = rows_equal(ten, to_tensors(o2.past_key_values), 0, len(ids))
        if "threads1" in probes and rid in ("sys.q0", "disj.0"):
            torch.set_num_threads(1)
            o2, w1, c1 = prefill(ids)
            torch.set_num_threads(a.threads)
            pr["threads1_bad_tensors"] = rows_equal(ten, to_tensors(o2.past_key_values), 0, len(ids))
            pr["threads1_prefill_wall_s"] = w1
        if "inc" in probes and r["family"] == "multi-turn" and r["parent"]:
            par = load_file(os.path.join(a.out, r["parent"] + ".safetensors"))  # round-trip through stored bytes
            P = par["l00.k"].shape[1]
            assert ids[:P] == reqs[r["parent"]]["ids"]
            o2, w2, c2 = prefill(ids[P:], cache_from(par), P)
            inc = to_tensors(o2.past_key_values)
            pr["inc_prefix_rows_bad_tensors"] = rows_equal(ten, inc, 0, P)
            pr["inc_suffix_rows_bad_tensors"] = rows_equal(ten, inc, P, len(ids))
            pr["inc_prefill_wall_s"], pr["inc_prefill_cpu_s"], pr["inc_new_tokens"] = w2, c2, len(ids) - P
            pr["inc_logits_equal"] = bool(torch.equal(o.logits[0, -1], o2.logits[0, -1]))
            pr["inc_logits_maxabs"] = float((o.logits[0, -1].float() - o2.logits[0, -1].float()).abs().max())
        if "decode" in probes and r["decode"]:
            toks, past, _ = greedy(o.past_key_values, o.logits[0, -1], len(ids), r["decode"])
            dec = to_tensors(past)
            full_ids = ids + toks
            o3, w3, c3 = prefill(full_ids)
            full = to_tensors(o3.past_key_values)
            n = len(full_ids) - 1  # decoded cache holds all but the last generated token's KV
            pr["decode_tokens"] = len(toks)
            pr["decode_vs_full_prefix_bad_tensors"] = rows_equal(dec, full, 0, len(ids))
            pr["decode_vs_full_generated_bad_tensors"] = rows_equal(dec, full, len(ids), n)
            d = max(float((dec[k][:, len(ids):n].float() - full[k][:, len(ids):n].float()).abs().max()) for k in dec)
            pr["decode_vs_full_generated_maxabs"] = d
            save_file(dec, os.path.join(a.out, rid + ".decoded.safetensors"))
        if "batch2" in probes and rid == "sys.q0":
            other = reqs["sys.q1"]["ids"]
            L = max(len(ids), len(other))
            pad = m.config.pad_token_id or m.config.eos_token_id or 0
            if isinstance(pad, list):
                pad = pad[0]
            x = torch.tensor([ids + [pad] * (L - len(ids)), other + [pad] * (L - len(other))])
            am = torch.tensor([[1] * len(ids) + [0] * (L - len(ids)), [1] * len(other) + [0] * (L - len(other))])
            with torch.no_grad():
                ob = m(input_ids=x, attention_mask=am, past_key_values=DynamicCache(), use_cache=True)
            pr["batch2_bad_tensors"] = rows_equal(ten, to_tensors(ob.past_key_values, 0, len(ids)), 0, len(ids))
        if "cont" in probes and r["parent"]:
            pf = os.path.join(a.out, r["parent"] + ".reuse.safetensors")  # lineage: the parent's own stored object
            par = load_file(pf if os.path.exists(pf) else os.path.join(a.out, r["parent"] + ".safetensors"))
            pids = reqs[r["parent"]]["ids"]
            P = 0
            while P < min(len(pids), len(ids)) and pids[P] == ids[P]:
                P += 1
            P = min(P, len(ids) - 1)
            for k in par:
                par[k] = par[k][:, :P].contiguous()
            o4, w4, c4 = prefill(ids[P:], cache_from(par), P) if P > 0 else prefill(ids)
            # the object a prefix-caching producer would hold: the parent's prefix bytes + rows computed on top
            save_file(to_tensors(o4.past_key_values), os.path.join(a.out, rid + ".reuse.safetensors"))
            t1, _, lg1 = greedy(o.past_key_values, o.logits[0, -1], len(ids), 16)
            t2, _, lg2 = greedy(o4.past_key_values, o4.logits[0, -1], len(ids), 16)
            pr["cont_shared_prefix_tokens"] = P
            pr["cont_reused_prefix_rows_bad_tensors"] = rows_equal(ten, to_tensors(o4.past_key_values), 0, P)
            pr["cont_suffix_rows_bad_tensors"] = rows_equal(ten, to_tensors(o4.past_key_values), P, len(ids))
            pr["cont_tokens_equal"] = t1 == t2
            pr["cont_logits_bytes_equal"] = bool(torch.equal(lg1, lg2))
            pr["cont_logits_maxabs"] = float((lg1 - lg2).abs().max())
            pr["cont_suffix_prefill_wall_s"], pr["cont_suffix_prefill_cpu_s"] = w4, c4
        if pr:
            meta["probes"][rid] = pr
        print(rid, len(ids), f"{wall:.3f}s", payload, pr, flush=True)
    json.dump(meta, open(os.path.join(a.out, "meta.json"), "w"), indent=1, default=str)


if __name__ == "__main__":
    main()
