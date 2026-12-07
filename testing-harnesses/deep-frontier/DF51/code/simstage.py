"""Simulate staged dictionary-trial policies on DF51 trial matrices (TestDF51TrialMatrix output).
usage: python3 -I simstage.py MATRIX.jsonl [MATRIX...]
Policy (frac q, slack s, min m): with >= m probe blocks, stage 0 = blocks j % q == 0; candidates whose stage-0
net is below the best stage-0 net minus (no-dictionary coded size estimate)/s are dropped; survivors are judged
on all blocks. Reports agreement with full trials, regret in batch bytes (net of the full winner minus net of the
policy winner, both on full probe costs) and trial work (blocks coded) relative to full trials."""
import json, sys
B = [json.loads(l) for f in sys.argv[1:] for l in open(f)]
def net(c, cost0, blocks, m, idx):
    return (cost0 - sum(c["costs"][j] for j in idx)) * blocks // m - 2 * c["stream"]
def choose(b, q, s, mn):
    cs = b["cands"]; n = len(cs[0]["costs"]); blocks = b["blocks"]
    allidx = list(range(n))
    work = 0
    alive = list(range(1, len(cs)))
    if q > 1 and n >= mn:
        idx0 = [j for j in allidx if j % q == 0]; m0 = len(idx0)
        c0 = sum(cs[0]["costs"][j] for j in idx0)
        nets = {i: net(cs[i], c0, blocks, m0, idx0) for i in alive}
        top = max([0] + list(nets.values()))
        margin = c0 * blocks // m0 // s
        work += len(cs) * m0
        alive = [i for i in alive if nets[i] >= top - margin]
        work += (len(alive) + 1) * (n - m0)
    else:
        work += len(cs) * n
    c0 = sum(cs[0]["costs"])
    best, bn = 0, 0
    for i in alive:
        v = net(cs[i], c0, blocks, n, allidx)
        if v > bn: best, bn = i, v
    return best, bn, work
def run(q, s, mn):
    agree = 0; regret = 0; tot = 0; w = 0; wf = 0; worst = 0
    for b in B:
        f, fn, fw = choose(b, 1, s, mn); p, pn, pw = choose(b, q, s, mn)
        cs = b["cands"]; c0 = sum(cs[0]["costs"]); n = len(cs[0]["costs"])
        pfull = 0 if p == 0 else net(cs[p], c0, b["blocks"], n, range(n))
        agree += f == p; r = fn - pfull; regret += r; tot += b["total"]; w += pw; wf += fw
        worst = max(worst, r / max(1, b["total"]))
    return agree, len(B), regret, regret / tot, worst, w / wf
print("q\tslack\tmin\tagree\tregret_B\tregret/logical\tworst/logical\twork")
for q in (4, 8):
    for s in (8, 16, 32, 64, 128, 256):
        for mn in (8,):
            a, n, r, rr, wst, wk = run(q, s, mn)
            print(f"{q}\t{s}\t{mn}\t{a}/{n}\t{r}\t{rr:.2e}\t{wst:.2e}\t{wk:.3f}")
