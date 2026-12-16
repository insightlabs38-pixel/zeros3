#!/usr/bin/env python3
"""F44 Part C: recompute vs load economics.

MEASURED inputs: CPU prefill wall time per request (capture meta.json, 4 threads), KV bytes per token, the engine's
whole-read decode throughput (lab F44ROW read rows) and wire ratios (standalone DEFLATE estimates, chunkshuf.py).
SIMULATED link: load(P) = RTT * round_trips + P*bytes_per_token*wire_ratio/BW + P*bytes_per_token/decode_rate,
with round_trips = negotiate + fetch (2) for one object. GPU rows are a labelled MODEL with assumed constants, not
measurements. Output: break-even bandwidth (load == recompute) per prefix length and RTT, and the
recompute/load time ratio on a grid of shaped links.
"""
import argparse, json, math


def fit(meta):
    xs, ys = [], []
    for r in meta["requests"].values():
        xs.append(r["tokens"]); ys.append(r["prefill_wall_s"])
    # least squares y = a*T + b*T^2 (prefill has a quadratic attention term); no intercept
    s11 = sum(x * x for x in xs); s12 = sum(x ** 3 for x in xs); s22 = sum(x ** 4 for x in xs)
    t1 = sum(x * y for x, y in zip(xs, ys)); t2 = sum(x * x * y for x, y in zip(xs, ys))
    det = s11 * s22 - s12 * s12
    a = (t1 * s22 - t2 * s12) / det; b = (s11 * t2 - s12 * t1) / det
    res = max(abs(a * x + b * x * x - y) / y for x, y in zip(xs, ys))
    return a, b, res


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--meta", required=True)
    ap.add_argument("--decode-MBps", type=float, required=True, help="measured engine whole-read throughput")
    ap.add_argument("--wire-ratio", type=float, default=1.0)
    ap.add_argument("--label", required=True)
    ap.add_argument("--gpu-model", action="store_true")
    a = ap.parse_args()
    if a.gpu_model:
        gpu_model()
    meta = json.load(open(a.meta))
    r0 = next(iter(meta["requests"].values()))
    bpt = r0["payload_bytes"] / r0["tokens"]
    ca, cb, res = fit(meta)
    print(f"ECON\t{a.label}\tmeasured\tbytes_per_token={bpt:.0f}\tprefill_s=({ca*1e3:.4f}ms*T + {cb*1e6:.5f}us*T^2)\tfit_max_rel_err={res:.2f}\tdecode_MBps={a.decode_MBps}\twire_ratio={a.wire_ratio}")
    dec = a.decode_MBps * 1e6
    for P in (256, 1024, 1900):
        rec = ca * P + cb * P * P
        for rtt_ms in (0.1, 1, 10, 50):
            fixed = 2 * rtt_ms / 1e3 + P * bpt / dec
            if fixed >= rec:
                be = "never"
            else:
                be = f"{P * bpt * a.wire_ratio / (rec - fixed) / 1e6:.1f}MB/s"
            print(f"ECON\t{a.label}\tbreakeven\tP={P}\trecompute_s={rec:.3f}\trtt_ms={rtt_ms}\tdecode_s={P*bpt/dec:.3f}\tbreakeven_bw={be}")
        for gbit in (0.1, 1, 10, 100):
            bw = gbit * 1e9 / 8
            for rtt_ms in (1, 10):
                load = 2 * rtt_ms / 1e3 + P * bpt * a.wire_ratio / bw + P * bpt / dec
                print(f"ECON\t{a.label}\tgrid\tP={P}\tlink_gbit={gbit}\trtt_ms={rtt_ms}\tload_s={load:.4f}\trecompute_s={rec:.4f}\trecompute_over_load={rec/load:.2f}")


def gpu_model():
    """MODEL, not measured: prefill time per token = 2*params/(peak_flops*mfu); attention term ignored, so recompute time is
    underestimated and breakeven bandwidth overstated at long prompts. Reference geometries are public
    configs; peak 989e12 dense bf16 (H100 SXM datasheet), mfu 0.4 assumed."""
    peak, mfu = 989e12, 0.4
    for name, params, L, kvh, d in (("8B-GQA(L32,kv8,d128)", 8.0e9, 32, 8, 128), ("70B-GQA(L80,kv8,d128)", 70e9, 80, 8, 128),
                                    ("Qwen2.5-0.5B(L24,kv2,d64)", 0.49e9, 24, 2, 64)):
        bpt = 2 * L * kvh * d * 2
        tpt = 2 * params / (peak * mfu)
        print(f"ECON\tGPU-MODEL\t{name}\tbytes_per_token={bpt}\tprefill_us_per_token={tpt*1e6:.3f}\tbreakeven_bw={bpt/tpt/1e9:.2f}GB/s(no RTT, no decode)")


if __name__ == "__main__":
    main()
