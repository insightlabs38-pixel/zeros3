#!/usr/bin/env python3
"""Summarize native retention receipts without conflating disk and frame bytes."""
import pathlib
import sys

p=pathlib.Path(sys.argv[1])
groups={}
for line in p.read_text().splitlines():
    if ' row ' not in line:
        continue
    d=dict(x.split('=') for x in line.split(' row ',1)[1].split())
    k=(int(d.get('target',8192)),d['stripe'],d['threshold'])
    groups.setdefault(k,[]).append(d)

print('# target striped trigger cycles final_alloc peak_alloc cumulative_alloc final_reported_copy max_reported_copy final_object_count')
for (size,striped,trigger), rows in sorted(groups.items()):
    rows.sort(key=lambda r:int(r['cycle']))
    if [int(r['cycle']) for r in rows] != list(range(len(rows))):
        raise ValueError("incomplete or duplicate cycle",size,striped,trigger)
    physical=[int(x['physical']) for x in rows]
    copied=[int(x['copied']) for x in rows]
    assert sum(copied)==int(rows[-1]['copy_total'])
    print(size, striped, trigger,len(rows),physical[-1],max(physical),sum(physical),
        sum(copied),max(copied),rows[-1]['current'])
