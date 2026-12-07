import pathlib
import collections
import statistics
import sys

cases = collections.defaultdict(list)
for file in map(pathlib.Path, sys.argv[1:]):
    width = int(file.stem[1:])
    pending = None
    cells = 0
    for fields in filter(None, (line.split() for line in file.read_text().splitlines())):
        event, *values = fields
        if event == "MA282":
            assert pending is None
            pending = tuple(map(int, values))
        if event == "TOTAL282":
            size, clients, repeat, n = map(int, values)
            assert pending is not None and (size, clients, repeat) == pending[:3]
            groups, p50, p95, largest, wide, wide_work = pending[3:]
            assert 0 < p50 <= p95 <= largest
            assert (largest > 64) == bool(wide) == bool(wide_work)
            assert 0 <= wide <= groups and 0 <= wide_work <= n
            cases[width, size, clients, repeat].append((groups, largest, wide, wide_work, n))
            cells += 1
            pending = None
    assert cells == 48 and pending is None, file
print("P\tsize\tclients\trepeated\truns\tmax_records_min\tmax_records_max\twide_group_pct_min\twide_group_pct_max\twide_record_pct_min\twide_record_pct_max")
for k, observations in sorted(cases.items()):
    groups = [100 * w/g for g, _, w, _, _ in observations]
    records = [100 * w/n for _, _, _, w, n in observations]
    largest = [q[1] for q in observations]
    print(*k, len(observations), min(largest), max(largest), *(f"{f:.2f}" for f in (min(groups),max(groups),min(records),max(records))), sep="\t")
narrow = [x for k, obs in cases.items() if k[2] <= 32 for x in obs]
assert all(x[2] == 0 for x in narrow)
wide = [x for k, obs in cases.items() if k[2] == 128 for x in obs]
print(f"# <=32 clients: {len(narrow)} cells, {sum(x[0] for x in narrow)} groups, {sum(x[4] for x in narrow)} candidates")
print(f"# 128 clients: {len(wide)} cells; candidate share in wide groups {min(x[3]/x[4] for x in wide):.2%} to {max(x[3]/x[4] for x in wide):.2%}; median {statistics.median(x[3]/x[4] for x in wide):.2%}")
for r in (0, 1):
    obs = [x for k, a in cases.items() if k[2] == 128 and k[3] == r for x in a]
    print(f"# 128 clients (repeated={r}): {min(x[3]/x[4] for x in obs):.2%} to {max(x[3]/x[4] for x in obs):.2%}, max group {max(x[1] for x in obs)}")
