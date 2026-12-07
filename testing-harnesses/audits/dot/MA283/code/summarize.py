import pathlib
import statistics
import sys

values = {}
for line in pathlib.Path(sys.argv[1]).read_text().splitlines():
    if not line.startswith("MA283 "):
        continue
    _, key, round_id, arm, payload, allocated, ns = line.split()
    values[key, int(round_id), int(arm)] = (int(payload), int(allocated), int(ns))
assert len(values) == 7 * 7 * 3
print("geometry\tbytes\tstock_alloc_B_per_get\tnew_alloc_B_per_get\tmedian_new_wall\tmedian_AA_wall\tnew_min_wall\tnew_max_wall")
for key in dict.fromkeys(k for k, _, _ in values):
    def row(r, a):
        return values[key,r,a]
    stock, patch = (statistics.median(row(r,a)[1] for r in range(7)) / 20 for a in (0,1))
    new, same = [[row(r,a)[2]/row(r,0)[2] for r in range(7)] for a in (1,2)]
    print(key, row(0,0)[0], f"{stock:.0f}", f"{patch:.0f}", *(f"{r:.4f}" for r in (statistics.median(new),statistics.median(same),min(new),max(new))), sep="\t")
