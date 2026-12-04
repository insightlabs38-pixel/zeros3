"""Summarize DF31 continuity lanes: per lane medians over samples."""
import json, statistics, sys
from collections import defaultdict
rows = defaultdict(list)
for line in open(sys.argv[1]):
    r = json.loads(line)
    rows[r["lane"]].append(r)
def med(v): return statistics.median(v) if v else 0
print("lane n | work s cpu s | failed during | stall ms during | GET p50/p99 before->during->after | PUT p99 during | written MB | remote put/get MB | objects | alloc MB")
for lane, rs in rows.items():
    f = lambda k: med([r[k] for r in rs])
    ph = lambda p, k: med([r[p][k] for r in rs])
    print(f"{lane} {len(rs)} | {f('maint_wall_s'):.1f} {f('maint_cpu_s'):.1f} | {ph('during','failed'):.0f} | {ph('during','longest_stall_ms'):.0f} | "
          f"{ph('before','get_p50_ms'):.2f}/{ph('before','get_p99_ms'):.1f} -> {ph('during','get_p50_ms'):.2f}/{ph('during','get_p99_ms'):.1f} -> {ph('after','get_p50_ms'):.2f}/{ph('after','get_p99_ms'):.1f} | "
          f"{ph('during','put_p99_ms'):.1f} | {f('maint_bytes_written')/1e6:.1f} | {f('remote_put_bytes')/1e6:.1f}/{f('remote_get_bytes')/1e6:.1f} | "
          f"{f('remote_objects'):.0f} | {f('alloc_before')/1e6:.1f}->{f('alloc_after')/1e6:.1f}")
    for r in rs:
        print("   samples: wall %.1f cpu %.1f passes %s during ops/s %.0f failed %d" % (r["maint_wall_s"], r["maint_cpu_s"], r["passes"], r["during"]["ops_per_s"], r["during"]["failed"]))
