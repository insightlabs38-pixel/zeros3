#!/usr/bin/env python3
"""Run a DF19 load matrix over one or more engine arms.

usage: matrix.py OUT PLAN --root FIXTURES --store NAME=DIR... --arm NAME=TEST_BINARY...
                 [--procs 2] [--cpus 0,1] [--seconds 10] [--warm 3] [--only SUBSTR]

Every point runs each arm in turn, alternating the arm order between points
(ABAB.., then BABA..) so slow drift on the host does not favour one arm.
Each run goes through run.py, which appends a receipt (command, env,
revision, source hashes, wall/CPU, peak RSS, status) to OUT/receipts.jsonl;
the DF19_LOAD row of every run is appended to OUT/rows.jsonl with its arm.
A point already present in rows.jsonl is skipped, so an interrupted matrix
resumes where it stopped.
"""
import argparse, json, os, subprocess, sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
MIXED = 'r4k:4,r64k:3,whole:1,small:2'
SINGLE = {'r4k': 'r4k', 'r64k': 'r64k', 'whole': 'whole', 'small': 'small', 'seq': 'seq'}

# Plans: lists of (mix label, mix spec, popularity, clients, extra env).
PLANS = {
    # Screening: every class alone at four concurrencies, the mixed workload at
    # seven, and the mixed workload with skewed popularity.
    'screen': [(k, v, 'uniform', c, {}) for k, v in SINGLE.items() for c in (1, 4, 16, 64)]
            + [('mixed', MIXED, 'uniform', c, {}) for c in (1, 2, 4, 8, 16, 32, 64)]
            + [('mixed-zipf', MIXED, 'zipf:1.1', c, {}) for c in (4, 32)],
    # Background writes during reads, cold first contact and one hot key.
    'stress': [('mixed-puts', MIXED, 'uniform', c, {'ZEROS3_DF19_PUTS': '1'}) for c in (4, 32)]
            + [('mixed-cold', MIXED, 'uniform', c, {'ZEROS3_DF19_COLD': '1'}) for c in (4, 32)]
            + [('mixed-hot', MIXED, 'hot', c, {}) for c in (4, 32)],
    'wide': [('mixed', MIXED, 'uniform', c, {}) for c in (128, 256)],
    # Reads during PUT/overwrite/DELETE and online GC + repack passes.
    'maint': [('mixed-maint', MIXED, 'uniform', c, {'ZEROS3_DF19_MAINT': '1'}) for c in (4, 32)],
    'smoke': [('mixed', MIXED, 'uniform', 4, {})],
    # Verified chunk cache budget (arms set ZEROS3_CHUNK_CACHE_MIB).
    'cache': [('mixed', MIXED, 'uniform', 16, {}), ('mixed-zipf', MIXED, 'zipf:1.1', 16, {}),
              ('r4k', 'r4k', 'uniform', 16, {}), ('r4k-zipf', 'r4k', 'zipf:1.1', 16, {})],
    # Low-concurrency bulk reads (arms set ZEROS3_PIPE_WORKERS).
    'pipe': [('whole', 'whole', 'uniform', c, {}) for c in (1, 2)] + [('seq', 'seq', 'uniform', 1, {})]
          + [('mixed', MIXED, 'uniform', c, {}) for c in (1, 2, 8)],
    # Frozen held-out confirmation.
    'confirm': [('r4k', 'r4k', 'uniform', c, {}) for c in (4, 64)] + [('r64k', 'r64k', 'uniform', 16, {})]
             + [('whole', 'whole', 'uniform', c, {}) for c in (1, 16)] + [('small', 'small', 'uniform', 16, {})]
             + [('seq', 'seq', 'uniform', 4, {})] + [('mixed', MIXED, 'uniform', c, {}) for c in (2, 8, 32)]
             + [('mixed-zipf', MIXED, 'zipf:1.1', 8, {}), ('mixed-hot', MIXED, 'hot', 8, {})]
             + [('mixed-puts', MIXED, 'uniform', 8, {'ZEROS3_DF19_PUTS': '1'}), ('mixed-cold', MIXED, 'uniform', 8, {'ZEROS3_DF19_COLD': '1'})],
    'fair': [('mixed', MIXED, 'uniform', c, {}) for c in (2, 4, 16, 64)]
          + [('mixed-zipf', MIXED, 'zipf:1.1', c, {}) for c in (4, 32)],
}


def kv(items):
    out = {}
    for it in items:
        k, v = it.split('=', 1)
        out[k] = v
    return out


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('out', type=Path)
    ap.add_argument('plan', choices=sorted(PLANS))
    ap.add_argument('--root', required=True)
    ap.add_argument('--store', action='append', required=True)
    ap.add_argument('--arm', action='append', required=True)
    ap.add_argument('--procs', default='2')
    ap.add_argument('--seconds', default='10')
    ap.add_argument('--warm', default='3')
    ap.add_argument('--only', default='')
    ap.add_argument('--cpus', default='', help='taskset CPU list for every run (e.g. 0,1)')
    ap.add_argument('--env', action='append', default=[], help='extra NAME=VALUE for every run')
    a = ap.parse_args()
    stores, arms, extra = kv(a.store), kv(a.arm), kv(a.env)
    a.out.mkdir(parents=True, exist_ok=True)
    rows = a.out / 'rows.jsonl'
    done = set()
    if rows.exists():
        for line in rows.open():
            r = json.loads(line)
            done.add((r['arm'], r['store_label'], r['mix_label'], r['pop'], r['clients'], r['procs']))
    points = [(s, p) for s in stores for p in PLANS[a.plan] if a.only in f'{s}/{p[0]}']
    for i, (store, (label, mix, pop, clients, env)) in enumerate(points):
        order = list(arms) if i % 2 == 0 else list(arms)[::-1]
        for arm in order:
            key = (arm, store, label, pop, clients, a.procs)
            if key in done:
                continue
            log = a.out / f'{arm}-{store}-{label}-{pop.replace(":", "")}-{clients}-p{a.procs}.log'
            e = dict(os.environ, GOMAXPROCS=a.procs, ZEROS3_DF19_ROOT=a.root, ZEROS3_DF19_STORE=stores[store],
                     ZEROS3_DF19_CLIENTS=str(clients), ZEROS3_DF19_SECONDS=a.seconds, ZEROS3_DF19_WARM=a.warm,
                     ZEROS3_DF19_MIX=mix, ZEROS3_DF19_POP=pop, **env, **extra)
            pin = ['taskset', '-c', a.cpus] if a.cpus else []
            cmd = [sys.executable, str(HERE / 'run.py'), str(a.out / 'receipts.jsonl'), str(log), '--', *pin,
                   arms[arm], '-test.run', '^TestDF19Load$', '-test.v', '-test.timeout', '10m']
            rc = subprocess.run(cmd, env=e, stdout=subprocess.DEVNULL).returncode
            row = None
            for line in open(log):
                if 'DF19_LOAD ' in line:
                    row = json.loads(line.split('DF19_LOAD ', 1)[1])
            if row is None:
                print(f'{arm} {store} {label} {clients}: no row (exit {rc})', flush=True)
                continue
            row.update(arm=arm, store_label=store, mix_label=label, procs=a.procs, exit=rc)
            with rows.open('a') as f:
                f.write(json.dumps(row) + '\n')
            c = row['classes'].get('all', {})
            print(f"{arm:6} {store:8} {label:11} {pop:9} c={clients:3} ops/s={row['ops_per_s']:9.1f} "
                  f"MB/s={row['mb_per_s']:7.1f} cpu/op={row['cpu_ms_per_op']:6.2f}ms p99={c.get('p99_ms', 0):8.2f}ms rc={rc}",
                  flush=True)


if __name__ == '__main__':
    main()
