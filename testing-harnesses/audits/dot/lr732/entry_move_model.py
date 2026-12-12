#!/usr/bin/env python3
"""Count part-map entries moved, not object bytes, CPU, or Go heap bytes."""
import csv, random, sys

rng = random.Random(732)
writer = csv.writer(sys.stdout)
writer.writerow(("shape","sessions","parts_per_session","updates","distinct","skew",
                 "eager_entries_at_t0","lazy_max_writer_entries","lazy_total_writer_entries",
                 "pages_lower_bound_max_writer","pages_lower_bound_total_writer"))
cases = (
    ("narrow",16384,2,0),("narrow",16384,2,128),("narrow",16384,2,32768),
    ("wide",128,1024,0),("wide",128,1024,16),("wide",128,1024,128),
    ("wide",128,1024,2048),("extreme",16,10000,1024),
)
for shape,sessions,n,updates in cases:
    for skew in ("round_robin", "one_hot", "uniform"):
        seen=set()
        pages=set()
        for j in range(updates):
            i = 0 if skew=="one_hot" else (j%sessions if skew=="round_robin" else rng.randrange(sessions))
            p=rng.randrange(n)
            seen.add(i)
            pages.add((i,p//64))
        writer.writerow((shape,sessions,n,updates,len(seen),skew,
                         sessions*n,n if seen else 0,n*len(seen),
                         max((min(64,n-64*p) for _,p in pages),default=0),
                         sum(min(64,n-64*p) for _,p in pages)))
