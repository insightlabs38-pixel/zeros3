#!/usr/bin/env python3
"""abstat.py RUNDIR FAM...: H1 statistics from ab.sh receipts (FROZEN.md rules). Per family: optimize CPU and wall of
A0..A3 (mode 0) and B1..B3 (mode 3), the A/A difference |A0-A1|, paired reductions A_i - B_i, digest equality,
and maxrss from the F25RU line."""
import sys, re, statistics as st
d = sys.argv[1]
def rd(f, tag):
    t = open(f"{d}/{f}.{tag}.txt").read()
    m = re.search(r"F29STAGE\toptimize\tcpu=([\d.]+)\twall=([\d.]+)\trchar=(\d+)", t)
    dig = re.search(r"F29OUT\t.*digest=(\w+)", t).group(1)
    rss = int(re.search(r"maxrss_kib=(\d+)", t).group(1)) if "maxrss_kib" in t else 0
    ok = "verify_deep=ok" in t
    return float(m.group(1)), float(m.group(2)), int(m.group(3)), dig, rss, ok
for f in sys.argv[2:]:
    A = [rd(f, f"ab-a{i}") for i in range(4)]; B = [rd(f, f"ab-b{i}") for i in (1, 2, 3)]
    aa = abs(A[0][0] - A[1][0]); red = [A[i][0] - B[i - 1][0] for i in (1, 2, 3)]
    same = len({x[3] for x in A + B}) == 1; ok = all(x[5] for x in A + B)
    faster = max(b[0] for b in B) < min(a[0] for a in A) and st.median(red) > 3 * aa
    ma = st.median(a[0] for a in A[1:]); mb = st.median(b[0] for b in B)
    print(f"F29AB\t{f}\tA_cpu={[a[0] for a in A]}\tB_cpu={[b[0] for b in B]}\tAA={aa:.2f}\tmed_red={st.median(red):.2f}"
          f"\tcpu_ratio={mb/ma:.3f}\twall_A={st.median(a[1] for a in A[1:]):.2f}\twall_B={st.median(b[1] for b in B):.2f}"
          f"\trchar_ratio={st.median(b[2] for b in B)/st.median(a[2] for a in A[1:]):.3f}"
          f"\trss_A_MiB={st.median(a[4] for a in A[1:])//1024}\trss_B_MiB={st.median(b[4] for b in B)//1024}"
          f"\tdigest_same={same}\tverify={ok}\tfaster={faster}")
