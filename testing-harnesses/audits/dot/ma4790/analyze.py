"""Summarize 3-arm interleaved trials; fail on incomplete inputs."""
import re, statistics as st, sys
for path in sys.argv[1:]:
    rows = re.findall(r'MA4790 n=(\d+) round=(\d+) arm=(\d+) ns=(\d+) bytes=(\d+) mallocs=(\d+) journal_bytes=(\d+) tail_cap=(\d+)', open(path).read())
    d = {(int(n), int(r), int(a)): tuple(map(int, vals)) for n, r, a, *vals in rows}
    assert len(rows) == len(d) == 36
    print(path)
    for n in (64, 512):
        for a in range(3):
            arm = [d[n, r, a] for r in range(6)]
            print(n, a, "median(ns, bytes, mallocs, logical journal bytes, tail cap)", [st.median(m) for m in zip(*arm)], "journal extent", min(x[3] for x in arm), max(x[3] for x in arm))
        print("wins vs both controls (ns, bytes, mallocs)", [sum(d[n, r, 1][i] < min(d[n, r, 0][i], d[n, r, 2][i]) for r in range(6)) for i in (0, 1, 2)])
