#!/usr/bin/env python3
"""F44 shape determinism: are the KV rows of a token prefix byte-identical when the same prefix is computed
inside different prefill shapes?  For one token sequence (first request of a spec), compare rows [0,P) of
  full(P)            prefill of exactly P tokens
  full(T)            prefill of T > P tokens (longer prompt with the same prefix)
  chunk(C, T)        chunked prefill of T tokens in pieces of C (vLLM-style chunked prefill)
Prints one row per (P, T or C): tensors (of 2*layers) whose prefix rows differ, and the first differing layer.
"""
import argparse, json, sys, time
import torch
from transformers import AutoModelForCausalLM, DynamicCache

DT = {"fp32": torch.float32, "bf16": torch.bfloat16, "fp16": torch.float16}


def kv(cache):
    return [(l.keys[0], l.values[0]) for l in cache.layers]


def run(m, ids, past=None, start=0):
    with torch.no_grad():
        o = m(input_ids=torch.tensor([ids]), past_key_values=past if past is not None else DynamicCache(), use_cache=True,
              position_ids=torch.arange(start, start + len(ids)).unsqueeze(0))
    return o.past_key_values


def chunked(m, ids, c):
    past = DynamicCache()
    for s in range(0, len(ids), c):
        past = run(m, ids[s:s + c], past, s)
    return past


def cmp(a, b, P):
    bad, first = 0, None
    for li, ((ka, va), (kb, vb)) in enumerate(zip(kv(a), kv(b))):
        for x, y in ((ka, kb), (va, vb)):
            if not torch.equal(x[:, :P].contiguous().view(torch.uint8), y[:, :P].contiguous().view(torch.uint8)):
                bad += 1
                first = li if first is None else first
    return bad, first


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--model", required=True)
    ap.add_argument("--dtype", default="fp32")
    ap.add_argument("--spec", required=True)
    ap.add_argument("--rid", default="disj.0")
    ap.add_argument("--threads", type=int, default=4)
    ap.add_argument("--attn", default="sdpa")
    a = ap.parse_args()
    torch.set_num_threads(a.threads)
    m = AutoModelForCausalLM.from_pretrained(a.model, local_files_only=True, use_safetensors=True, trust_remote_code=False,
                                             dtype=DT[a.dtype], attn_implementation=a.attn).eval()
    ids = [r for r in json.load(open(a.spec))["requests"] if r["rid"] == a.rid][0]["ids"]
    L = 2 * m.config.num_hidden_layers
    print(f"# model={a.model} dtype={a.dtype} attn={a.attn} threads={a.threads} tensors={L} N={len(ids)}")
    Ts = [16, 63, 64, 65, 127, 128, 129, 256, 512, 1024, 1536]
    full = {T: run(m, ids[:T]) for T in Ts if T <= len(ids)}
    for P in [16, 64, 128, 256, 512, 1024]:
        for T in Ts:
            if P < T and T in full:
                bad, first = cmp(full[P], full[T], P)
                print(f"DET\tfull\tP={P}\tT={T}\tbad={bad}/{L}\tfirst_layer={first}")
    T = max(t for t in full)
    for C in [16, 64, 128, 256, 512]:
        ch = chunked(m, ids[:T], C)
        for P in [128, 512, T]:
            if P <= T:
                bad, first = cmp(full[T], ch, P)
                print(f"DET\tchunk\tC={C}\tT={T}\tP={P}\tbad={bad}/{L}\tfirst_layer={first}")
        # a chunked producer against an independent chunked producer that started from a shorter prompt
        bad, first = cmp(chunked(m, ids[:512], C), ch, 512)
        print(f"DET\tchunk-vs-chunk\tC={C}\tP=512\tbad={bad}/{L}\tfirst_layer={first}")


if __name__ == "__main__":
    main()
