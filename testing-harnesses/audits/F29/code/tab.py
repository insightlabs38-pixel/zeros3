#!/usr/bin/env python3
"""tab.py SUMFILE [phases]: compact table of F29SUM rows in KB."""
import sys
ph = sys.argv[2].split(",") if len(sys.argv) > 2 else ["s2", "s3", "s4"]
cols = ["phys", "solid", "keyxz", "roots", "roots_solid", "delta", "meta", "dead", "slack", "segs", "plan"]
print("store phase " + " ".join(cols) + " x_solid x_keyxz")
for l in open(sys.argv[1]):
    f = l.rstrip("\n").split("\t")
    if f[0] != "F29SUM": continue
    d = dict(x.split("=", 1) for x in f[1:])
    if d["phase"] not in ph: continue
    print("%-20s %s " % (d["store"], d["phase"]) + " ".join("%6d" % (int(d[c]) // 1000) for c in cols) + " %6s %6s" % (d["x_solid"], d["x_keyxz"]))
