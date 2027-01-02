"""prep.py DATA OUT: published graphs as lines "src dst w kind" and pairs of ends. SNAP's wiki-Vote, soc-Epinions1 and roadNet-PA; OpenFlights' routes, each airline an edge.
Weights: km between airports; elsewhere made up (a hash, 1 to 1000), and only the topology is authentic."""
import csv, gzip, math, random, sys
D, O = sys.argv[1], sys.argv[2]
def put(name, edges, n):
    edges.sort()
    with open(f'{O}/{name}.edges', 'w') as f: f.writelines(f'{a} {b} {w} {k}\n' for a, b, w, k in edges)
    v = sorted({x for e in edges for x in e[:2]}); r = random.Random(262)
    with open(f'{O}/{name}.pairs', 'w') as f: f.writelines(f'{r.choice(v)} {r.choice(v)}\n' for _ in range(n))
    print(name, len(v), 'vertices', len(edges), 'edges')
at = {}
for r in csv.reader(open(D + '/airports.dat', encoding='utf8')): at[r[0]] = (math.radians(float(r[6])), math.radians(float(r[7])))
def km(a, b):
    (p, q), (x, y) = at[a], at[b]
    return round(2 * 6371 * math.asin(math.sqrt(math.sin((x - p) / 2) ** 2 + math.cos(p) * math.cos(x) * math.sin((y - q) / 2) ** 2)))
put('flights', [(int(r[3]), int(r[5]), km(r[3], r[5]), r[0]) for r in csv.reader(open(D + '/routes.dat', encoding='utf8')) if r[3] in at and r[5] in at], 200)
for name, file, n in (('votes', 'wiki-Vote', 200), ('trust', 'soc-Epinions1', 100), ('roads', 'roadNet-PA', 24)):
    l = [tuple(map(int, x.split())) for x in gzip.open(f'{D}/{file}.txt.gz', 'rt') if x[0] != '#']
    put(name, [(a, b, 1 + (min(a, b) * 2654435761 + max(a, b) * 40503 >> 7) % 1000, 'e') for a, b in l], n)
