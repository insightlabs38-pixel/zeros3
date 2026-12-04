#!/usr/bin/env python3
import re
import sys
from pathlib import Path
from statistics import median

raw = Path(sys.argv[1])
cells = [('zeros3','bridge-dev'), ('redis','bridge-holdout'), ('jq','jq')]

def logdata(log):
    rows = {}
    cur = None
    for line in log.read_text().splitlines():
        start = re.search(r'^=== RUN\s+TestLR22Cleanup/threshold(\d+)/resection=(false|true)$', line)
        if start:
            cur = tuple(start.groups())
            rows[cur] = {}
        if cur is None:
            continue
        for marker in ('LR22STAGE same-clone', 'LR22STAGE before-repack', 'LR22STAGE after-repack',
                       'LR22REPACK', 'LR22RESECTION'):
            if marker in line:
                rows[cur][marker] = {k:int(v) for k,v in re.findall(r'(\w+)=(-?\d+)', line.split(marker,1)[1])}
    assert rows and all('LR22STAGE after-repack' in row for row in rows.values()), log
    return rows

print('family\tthreshold\tcontrol_alloc\tresect_alloc\tfinal_gain_B\tfinal_gain_pct\tpre_repack_gain_B\tcontrol_pack_write_B\ttreated_pack_write_B\tsection_recipe_wire_B\ttreated_gross_per_gain\tdelta_write_B\tretained_records_control\tretained_records_treated')
for family, name in cells:
    orig = logdata(raw/f'{name}.log')
    for threshold in ('50','100'):
        series = [orig]
        if threshold == '50':
            series.extend(logdata(p) for p in sorted(raw.glob(f'repeat-{family}-*.log')))
        def m(arm, marker, metric):
            return int(median(r[threshold,arm][marker][metric] for r in series))
        aa = lambda arm: m(arm, 'LR22STAGE after-repack', 'allocB')
        ba = lambda arm: m(arm, 'LR22STAGE before-repack', 'allocB')
        w = lambda arm: m(arm, 'LR22REPACK', 'packWriteB')
        copied = lambda arm: m(arm, 'LR22REPACK', 'copied')
        a, b, c, d = aa('false'), aa('true'), w('false'), w('true')
        wire = m('true','LR22RESECTION','wireB')
        gain = a-b
        per = f'{(d+wire)/gain:.3f}' if gain > 0 else '-'
        print(f'{family}\t{threshold}\t{a}\t{b}\t{gain}\t{gain/a*100:.3f}\t{ba("false")-ba("true")}\t{c}\t{d}\t{wire}\t{per}\t{d+wire-c}\t{copied("false")}\t{copied("true")}')
