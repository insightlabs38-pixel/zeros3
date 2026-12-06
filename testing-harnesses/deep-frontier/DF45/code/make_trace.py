#!/usr/bin/env python3
"""DF45 chronological trace over 14 epochs (deterministic): V family release i arrives at epoch 2i (same key: a
new version); C family release 0 at epoch 1, release 1 at epoch 5 (same keys); S objects at epoch 3, and again
under a second key at epoch 8 (recurrence). Epochs 9-13 have no writes. Every epoch then runs optimize -apply with
the lane's binary for that epoch (run_lane.py): the upgrade epochs are fixed by the schedule, not the trace.
usage: python3 -I make_trace.py MANIFEST OUT"""
import sys
rows = [l.rstrip("\n").split("\t") for l in open(sys.argv[1])][1:]
ops = []
for fam, kind, name, vi, size, sha in rows:
    vi = int(vi)
    base = name.rsplit("@", 1)[0]
    if kind == "V":
        ops.append((2 * vi, f"{fam}/{base}", fam, name))
    elif kind == "C":
        ops.append((1 if vi == 0 else 5, f"{fam}/{base}", fam, name))
    else:
        ops.append((3, f"{fam}/{base}", fam, name))
        ops.append((8, f"{fam}/again-{base}", fam, name))
ops.sort()
with open(sys.argv[2], "w") as f:
    f.write("seq\tepoch\top\tkey\tfamily\tname\n")
    for i, (e, k, fam, name) in enumerate(ops):
        f.write(f"{i}\t{e}\tput\t{k}\t{fam}\t{name}\n")
