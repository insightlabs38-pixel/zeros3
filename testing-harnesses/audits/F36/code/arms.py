#!/usr/bin/env python3
"""The F36 arms and workloads (frozen in FROZEN.md)."""
import sys
sys.path.insert(0, '/home/user/lab/code')
import cost

def arms():
    a = [('never', dict(policy='never')), ('pin', dict(policy='pin'))]
    for t in (0.25, 0.5, 0.75, 0.9):
        a.append((f'thr{int(t*100)}', dict(policy='thr', thr=t)))
    for n in ('S3std-region', 'S3std-internet', 'S3IA-region', 'S3GIR-region', 'S3GIR-internet', 'B2'):
        a.append(('cb:' + n, cost.cb_params(cost.PRICES[n])))
    return a

WORKLOADS = {
    # name: (workload, params)
    'edit':      ('edit',      dict(keys=100, size=500000, seals=4)),
    'append':    ('append',    dict(keys=100, size=400000, seals=4)),
    'churn':     ('churn',     dict(keys=100, size=500000, window=True, seals=4)),
    'immutable': ('immutable', dict(keys=40, size=1000000, window=True, seals=4)),
    'small':     ('small',     dict(keys=400, size=16000, window=True, seals=8)),
    'fanout':    ('fanout',    dict(keys=60, size=1000000, window=True, seals=4)),
    'real-dev':  ('real',      dict(real_dir='/home/user/lab/real/dev', keep=4, seals=1)),
    'real-held': ('real',      dict(real_dir='/home/user/lab/real/held', keep=4, seals=1)),
}
