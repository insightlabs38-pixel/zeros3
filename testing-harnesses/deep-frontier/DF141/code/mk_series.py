#!/usr/bin/env python3
"""SYNTHETIC version history of data the current record formats target. usage: mk_series.py OUT SEED"""
import json, math, os, random, struct, sys
out, r = sys.argv[1], random.Random(int(sys.argv[2]))
walks = [[0.0, r.uniform(.1, 3)] for _ in range(12)]
grid = [[int(900 * math.sin(i / 97) * math.cos(j / 61) + r.gauss(0, 3)) for j in range(601)] for i in range(601)]
rows = []; recs = []; logs = []
for v in range(4):
    d = os.path.join(out, f'{v:02d}'); os.makedirs(d)
    put = lambda n, b: open(os.path.join(d, n), 'wb').write(b)
    for n, w in enumerate(walks):
        xs = []
        for _ in range(60000):
            w[0] += r.gauss(0, w[1]); xs.append(w[0])
        put(f'series-{n}-{v}.f32' if n % 2 else f'series-{n}.f32', struct.pack(f'<{len(xs)}f', *xs))
    for _ in range(3000): grid[r.randrange(601)][r.randrange(601)] += 5
    put('grid.i16', b''.join(struct.pack('>601h', *g) for g in grid))
    rows += [f'{1700000000 + 60 * (len(rows) + i)},{r.randrange(40)},{r.gauss(20, 4):.2f},{r.choice(["ok", "ok", "ok", "late"])}' for i in range(40000)]
    put('table.csv', ('ts,sensor,value,state\n' + '\n'.join(rows)).encode())
    recs = [x for x in recs if r.random() > .1] + [dict(id=r.getrandbits(48), user=f'user{r.randrange(900)}', tags=r.sample(['a1', 'beta', 'core', 'dev', 'edge'], 2), score=round(r.random(), 4)) for _ in range(1500)]
    for i, x in enumerate(recs): put(f'rec-{x["id"]:012x}.json', json.dumps(x, indent=1).encode() * (1 + x['id'] % 9))
    logs += [f'2026-01-{1 + v:02d}T{r.randrange(24):02d}:{r.randrange(60):02d}:00Z host{r.randrange(8)} {r.choice(["GET", "PUT"])} /b/k{r.randrange(5000)} {r.choice([200, 200, 206, 404])} {r.randrange(1 << 20)}' for _ in range(30000)]
    put('access.log', '\n'.join(logs).encode())
