"""Simulate proxy-ranked dictionary trials on DF51 trial matrices (with proxy columns).
usage: python3 -I simproxy.py MATRIX.jsonl...
Policy (proxy p, keep K): every candidate and no-dictionary are coded with proxy coder p; the K best candidates by
proxy net (plus no dictionary) get the full trial; DF33's rule picks among them. Work = measured CPU of the proxy
trials + full trials of the kept, relative to full trials of all. Regret in batch bytes vs full trials."""
import json, sys
B = [json.loads(l) for f in sys.argv[1:] for l in open(f)]
def net(costs, c0, blocks, stream):
    return (c0 - sum(costs)) * blocks // len(costs) - 2 * stream
def full_pick(b, idx):
    cs = b["cands"]; c0 = sum(cs[0]["costs"]); best, bn = 0, 0
    for i in idx:
        v = net(cs[i]["costs"], c0, b["blocks"], cs[i]["stream"])
        if v > bn: best, bn = i, v
    return best, bn
print("proxy\tK\tagree\tregret_B\tregret/logical\tworst/logical\twork")
for px in ("p4_24", "p2_16", "p1_12"):
    for K in (1, 2, 3):
        agree = regret = tot = 0; wk = wf = 0.0; worst = 0
        for b in B:
            cs = b["cands"]; allc = list(range(1, len(cs)))
            f, fn = full_pick(b, allc)
            pc0 = sum(cs[0][px])
            ranked = sorted(allc, key=lambda i: -net(cs[i][px], pc0, b["blocks"], cs[i]["stream"]))
            keep = ranked[:K]
            p, pn = full_pick(b, keep)
            agree += f == p; r = fn - pn; regret += r; tot += b["total"]; worst = max(worst, r / b["total"])
            wf += sum(c["cpu"] for c in cs)
            wk += sum(c["cpu" + px[1:]] for c in cs) + cs[0]["cpu"] + sum(cs[i]["cpu"] for i in keep)
        print(f"{px}\t{K}\t{agree}/{len(B)}\t{regret}\t{regret/tot:.2e}\t{worst:.2e}\t{wk/wf:.3f}")
