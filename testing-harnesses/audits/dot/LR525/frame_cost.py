"""Receipt-based comparison; call with the two MA1572/MA1575 focused logs."""
import argparse
import re
from collections import defaultdict
from pathlib import Path
from statistics import median

def read_receipt(path):
    sizes = {}
    cases = defaultdict(list)
    for line in Path(path).read_text().splitlines():
        v = dict(re.findall(r"(\w+)=([\w-]+)", line))
        if " pack log=" in line:
            sizes[int(v["log"])] = int(v["physical"])
        if " exact pair=" in line:
            cases[int(v["log"]), int(v["cache"]), v["lane"]].append(
                (int(v["signed"]), int(v["bytes"]), int(v["gets"]))
            )
    return sizes, cases

def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("logs", nargs="+")
    p.add_argument("--requests", default=[64, 32, 4], type=float, nargs=3,
                   metavar=("SPARSE", "WIDE", "WHOLE"))
    p.add_argument("--stored", type=float, default=1, help="price per stored byte for the horizon")
    p.add_argument("--returned", type=float, default=1, help="price per returned byte")
    p.add_argument("--get", type=float, default=0, help="price per GET")
    a = p.parse_args()
    for path in a.logs:
        sizes, cases = read_receipt(path)
        for log in sorted(sizes.keys() - {16}):
            capacity = sizes[log] - sizes[16]
            for cache in (0, 64 << 20):
                total = a.stored * capacity
                print(f"log={log} cache={cache} stored_delta={capacity}")
                for lane, count in zip(("sparse", "wide", "whole"), a.requests):
                    v = cases[log, cache, lane]
                    b = cases[16, cache, lane]
                    assert len(v) == len(b) == 3, (log, cache, lane)
                    db = median(x[1] / x[0] - y[1] / y[0] for x, y in zip(v, b))
                    dg = median(x[2] / x[0] - y[2] / y[0] for x, y in zip(v, b))
                    total += count * (db * a.returned + dg * a.get)
                    print(f"  {lane:6s} returned_delta/request={db:9.2f} get_delta/request={dg:.4f}")
                print(f"  weighted_delta={total:.4f}")

if __name__ == "__main__":
    main()
