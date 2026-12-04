import csv
from pathlib import Path
from sys import stdout

out = csv.writer(stdout, delimiter='\t', lineterminator='\n')
out.writerow('family rtt_ms link_mbit warm_request saving_bytes stale_reject_packet stale_reject_reply warm_probability_break_even_pct'.split())
for line in Path('followup.log').read_text().splitlines():
    if not line.startswith('STALE,'):
        continue
    _, family, rows, req, nack, raw, reply, _, _, _ = line.split(',')
    req, nack, raw = map(int, (req, nack, raw))
    saving = raw - req
    for rtt in (1, 25, 80):
        for rate in (10, 100, 1000):
            # Per-op successful savings, vs starting with direct stateless
            # raw. A bad hint incurred one extra round trip and argument/error
            # bytes before stateless fallback. Simplified serialization cost.
            delay = rtt/1000 + (req+nack)*8/(rate*10**6)
            gain = saving*8/(rate*10**6)
            out.writerow([family, rtt, rate, req, saving, req, nack, round(100*delay/(gain+delay),3)])
