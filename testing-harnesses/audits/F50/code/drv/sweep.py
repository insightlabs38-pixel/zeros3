"""F50 topology sweep: arms x workloads x rounds, interleaved (the arm order rotates each round; one run at a time).
usage: sweep.py OUT.jsonl ROUNDS BIN SPEC[:settle] ... [--map SPEC=map]  Research harness only."""
import json, subprocess, sys, os

out, rounds, binp = sys.argv[1], int(sys.argv[2]), sys.argv[3]
specs = []
maps = {}
for x in sys.argv[4:]:
    if x.startswith('map:'):
        k, v = x[4:].split('=', 1)
        maps[k] = v
    else:
        specs.append(x)
ARMS = [
    ('p1', ['--parts', '1']),
    ('p1aa', ['--parts', '1']),          # A/A: the same arm again in the same round
    ('p2', ['--parts', '2']),
    ('p4', ['--parts', '4']),
    ('p1ref', ['--parts', '1', '--replog', 'ref']),
    ('p1pay', ['--parts', '1', '--replog', 'payload']),
]
here = os.path.dirname(os.path.abspath(__file__))
for r in range(rounds):
    for s in specs:
        spec, _, settle = s.partition(':')
        arms = list(ARMS)
        if os.path.basename(spec) in maps:
            arms.append(('p4aff', ['--parts', '4', '--map', maps[os.path.basename(spec)]]))
        k = r % len(arms)
        arms = arms[k:] + arms[:k]
        for name, extra in arms:
            label = '%s-%s-r%d' % (os.path.basename(spec).replace('.json', ''), name, r)
            cmd = [sys.executable, '-I', os.path.join(here, 'run_topo.py'), '--bin', binp, '--spec', spec, '--conc', '32',
                   '--label', label, '--settle', settle or '0', '--verify', '1'] + extra
            p = subprocess.run(cmd, capture_output=True, text=True)
            if p.returncode != 0 or not p.stdout.strip():
                sys.stderr.write('FAILED %s\n%s\n' % (label, p.stderr[-2000:]))
                continue
            row = json.loads(p.stdout.strip().splitlines()[-1])
            row.update(arm=name, round=r)
            with open(out, 'a') as f:
                f.write(json.dumps(row) + '\n')
            print(label, round(row['load_ops_per_s']), row['load_lat_ms']['p50'], row['verify'].get('mismatches'), flush=True)
