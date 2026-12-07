import pathlib
import statistics
import sys

print("corpus\twidth\tlane\tmode\tmedian_wall_ratio\tmin_wall_ratio\tmax_wall_ratio\thint_hit_fraction")
for file in map(pathlib.Path, sys.argv[1:]):
    data = {}
    for line in file.read_text().splitlines():
        if not line.startswith("LR167 "):
            continue
        n, lane, turn, mode, repetitions, hits, ns = map(int, line.split()[1:])
        key = n, lane, turn, mode
        assert key not in data
        data[key] = ns, hits / (n * repetitions)
    assert len(data) == 6 * 7 * 6 * 5
    for n, lane, mode in sorted({(n,l,m) for n,l,_,m in data if m}):
        r = [data[n,lane,t,mode][0] / data[n,lane,t,0][0] for t in range(6)]
        h = statistics.median(data[n,lane,t,mode][1] for t in range(6))
        print(file.stem, n, lane, mode, *(f"{v:.4f}" for v in [statistics.median(r), min(r), max(r), h]), sep="\t")
