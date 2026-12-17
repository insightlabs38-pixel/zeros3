# DF81 screen: can raw residual-program lengths pick between the residual and demoted-residual frames?
# input: per-frame "z1 z2 r1 r2 lits" (DEFLATEd resid, DEFLATEd demoted resid, raw lengths, v1 program).
import sys
rows = [list(map(int, l.split())) for l in open(sys.argv[1]) if l.strip()]
best = sum(min(z1, z2) for z1, z2, *_ in rows)
print(f"frames {len(rows)}; demote wins {sum(z2 < z1 for z1, z2, *_ in rows)}; best {best} B; resid only {100*(sum(r[0] for r in rows)/best-1):+.2f}%")
for eps in (0, 0.01, 0.05, 0.10):
    tot = both = 0
    for z1, z2, r1, r2, _ in rows:
        q = r2 / r1
        if abs(q - 1) <= eps:
            both += 1
            tot += min(z1, z2)
        else:
            tot += z2 if q < 1 else z1
    print(f"eps {eps:.2f}: regret {100*(tot/best-1):+.2f}%, both encoded {100*both/len(rows):.0f}%")
