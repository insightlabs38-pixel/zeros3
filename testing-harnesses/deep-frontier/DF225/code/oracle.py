#!/usr/bin/env python3
# The lab's states by their definition, from the stream's bytes, sharing no code with the engine:
#   latest: key k, value v, id id, order time (later offset wins among equal times)
#   window: key dir, value v (a number, exactly), id id, tumbling width W microseconds, no lateness
# Usage: oracle.py SOURCE LATEST.jsonl WINDOW.jsonl WIDTH_US  -> prints "ok ..." or the first difference, exit 1.
import json, sys
from fractions import Fraction
from decimal import Decimal, InvalidOperation
src, latest_dump, window_dump, width = sys.argv[1], sys.argv[2], sys.argv[3], int(sys.argv[4])

def num(s):
    if not isinstance(s, str):
        s = json.dumps(s)
    if s.strip() != s or s.lower() in ("nan", "inf", "-inf", "+inf", "infinity") or "/" in s or "_" in s:
        return None
    try:
        d = Decimal(s)
    except InvalidOperation:
        return None
    if not d.is_finite():
        return None
    return Fraction(d)

def dec(f):
    d = Decimal(f.numerator) / Decimal(f.denominator) if f.denominator != 1 else Decimal(f.numerator)
    s = format(d.normalize(), "f")
    if "." in s:
        s = s.rstrip("0").rstrip(".")
    return "0" if s in ("-0", "") else s

lat, win, seen = {}, {}, set()
off = 0
with open(src, "rb") as f:
    for raw in f:
        at = off
        off += len(raw)
        try:
            o = json.loads(raw)
            t = int(o["t"])
        except Exception:
            continue
        rid = o.get("id")
        if rid is not None:
            rid = rid if isinstance(rid, str) else json.dumps(rid)
            if rid in seen:
                continue
            seen.add(rid)
        k = o.get("k")
        if k is not None:
            v = o.get("v")
            v = v if isinstance(v, str) else json.dumps(v)
            cur = lat.get(k)
            if cur is None or t > cur[0] or (t == cur[0] and at > cur[1]):
                lat[k] = (t, at, v)
        d = o.get("dir")
        if d is not None:
            start = (t // width) * width
            w = win.setdefault((start, d), [0, 0, Fraction(0), None, None])
            w[0] += 1
            n = num(o.get("v"))
            if n is not None:
                w[1] += 1
                w[2] += n
                w[3] = n if w[3] is None or n < w[3] else w[3]
                w[4] = n if w[4] is None or n > w[4] else w[4]

bad = 0
got = [json.loads(l) for l in open(latest_dump)]
want = [{"key": k, "value": lat[k][2], "offset": lat[k][1], "time": lat[k][0]} for k in sorted(lat, key=lambda s: s.encode())]
if got != want:
    for i, (a, b) in enumerate(zip(got, want)):
        if a != b:
            print("latest differs at", i, a, b); break
    else:
        print("latest: lengths", len(got), len(want))
    bad = 1
got = [json.loads(l) for l in open(window_dump)]
want = []
for (start, d) in sorted(win, key=lambda x: (x[0], x[1].encode())):
    c, n, s, lo, hi = win[(start, d)]
    e = {"key": d, "window": start, "count": c}
    if n:
        e.update(values=n, sum=dec(s), min=dec(lo), max=dec(hi))
    want.append(e)
if got != want:
    for i, (a, b) in enumerate(zip(got, want)):
        if a != b:
            print("window differs at", i, a, b); break
    else:
        print("window: lengths", len(got), len(want))
    bad = 1
if not bad:
    print("ok: %d keys, %d windows, %d records with an id" % (len(lat), len(win), len(seen)))
sys.exit(bad)
