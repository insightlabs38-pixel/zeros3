#!/usr/bin/env python3
"""bscore.py RUNS FAMILY...: reconstruction-locality arms (code/bqueue.sh): placement off/on x arrival/recon layout.
Current objects: files per object (frag), cold GET device-read amplification and p50/p90 latency; retained historical
versions: packs holding the read's records, amplification, p50/p90; plus byte-hours, device writes and pass CPU."""
import sys, os, re
def kv(line, key):
    m = re.search(key + r"=([^\t\n]+)", line); return m.group(1) if m else "-"
print("family\tplace\tlayout\tfiles/obj\tcur_amp\tcur_p50_us\tcur_p90_us\thist_packs\thist_amp\thist_p50_us\thist_p90_us\tbyte_hours_GBh\twrites_MB\tpass_cpu_s")
for fam in sys.argv[2:]:
    for arm in ("off-arrival", "on-arrival", "on-recon", "off-recon"):
        f = os.path.join(sys.argv[1], f"b-{fam}-{arm}.txt")
        if not os.path.exists(f): continue
        fr = cur = hist = chk = ""; cpu = 0
        for l in open(f):
            if "\tfrag=end" in l: fr = l
            elif "\tcold=end" in l: cur = l
            elif "\thistcold=end" in l: hist = l
            elif l.startswith("F40CHECK"): chk = l
            elif l.startswith("F40PASS"): cpu += int(kv(l, "cpu_ms")) / 1000
        p, lay = arm.split("-")
        bh = float(kv(chk, "byte_hours")) / 1e9 if chk else 0; wr = int(kv(chk, "write_bytes")) / 1e6 if chk else 0
        print("\t".join([fam, p, lay, kv(fr, "files_mean"), kv(cur, "amp"), kv(cur, "cold_p50_us"), kv(cur, "cold_p90_us"),
              kv(hist, "packs_mean"), kv(hist, "amp"), kv(hist, "hist_p50_us"), kv(hist, "hist_p90_us"), f"{bh:.0f}", f"{wr:.1f}", f"{cpu:.1f}"]))
