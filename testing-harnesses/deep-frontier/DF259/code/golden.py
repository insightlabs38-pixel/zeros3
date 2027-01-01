#!/usr/bin/env python3
"""Writes testdata/df259/golden.json: small tables, queries, and what DuckDB says to them.
usage: golden.py QUERIES.sql OUT.json   (one query a line; duckdb 2.0.1)
DuckDB is asked with null order and integer division as PostgreSQL has them. Queries that it refuses are listed on standard error."""
import duckdb, json, random, sys, decimal, datetime

random.seed(259)
c = duckdb.connect()
c.execute("set default_null_order='postgres'"); c.execute("set integer_division=true"); c.execute("set timezone='UTC'")
N = lambda p, v: None if random.random() < p else v
T = {
 'a': ([('id', 'int64', 'BIGINT'), ('k', 'int32', 'INTEGER'), ('v', 'decimal(9,2)', 'DECIMAL(9,2)'), ('f', 'float64', 'DOUBLE'), ('s', 'text', 'VARCHAR'),
        ('d', 'timestamp', 'TIMESTAMP'), ('b', 'bool', 'BOOLEAN'), ('u', 'int64', 'BIGINT')],
       [(i, N(.2, random.randrange(8)), N(.1, decimal.Decimal(random.randrange(-500, 500)) / 100), N(.1, random.choice([-1.5, 0.0, -0.0, 2.25, 1e10, 0.1])),
         N(.15, random.choice(['x', 'y', 'zz', '%a_b', 'été', '', "o'k"])), N(.1, datetime.datetime(random.randrange(2020, 2024), random.randrange(1, 13), random.randrange(1, 29), random.choice([0, 0, 13]))),
         N(.2, random.random() < .5), N(.3, random.randrange(-5, 5))) for i in range(60)]),
 'c': ([('id', 'int64', 'BIGINT'), ('k', 'int32', 'INTEGER'), ('v', 'decimal(6,1)', 'DECIMAL(6,1)'), ('s', 'text', 'VARCHAR'), ('w', 'int64', 'BIGINT')],
       [(i, N(.2, random.randrange(12)), N(.1, decimal.Decimal(random.randrange(-50, 50)) / 10), N(.15, random.choice(['x', 'y', 'q', 'zz'])), random.randrange(5)) for i in range(40)]),
 'e': ([('id', 'int64', 'BIGINT'), ('k', 'int32', 'INTEGER')], []),
}
def text(v):
    if v is None or isinstance(v, bool): return v
    if isinstance(v, float): return repr(v)
    if isinstance(v, decimal.Decimal): return format(v, 'f')
    if isinstance(v, datetime.datetime): return v.strftime('%Y-%m-%dT%H:%M:%SZ')
    return str(v)
out = {'tables': {}, 'queries': []}
for n, (cols, rows) in T.items():
    c.execute(f"create table {n} ({', '.join(a + ' ' + t + (' not null' if a in ('id', 'w') else '') for a, _, t in cols)})")
    if rows: c.executemany(f"insert into {n} values ({','.join('?' * len(cols))})", rows)
    out['tables'][n] = {'fields': [{'name': a, 'type': z, 'nullable': a not in ('id', 'w')} for a, z, _ in cols], 'rows': [[text(v) for v in r] for r in rows]}
for q in open(sys.argv[1]):
    q = q.strip()
    if not q: continue
    try: rows = c.execute(q).fetchall()
    except Exception as e:
        print('refused:', q, '|', str(e).split('\n')[0][:100], file=sys.stderr); continue
    if len(rows) > 64:
        print('too long:', q, len(rows), file=sys.stderr); continue
    out['queries'].append({'sql': q, 'ordered': 'order by' in q.lower().rsplit(')', 1)[-1], 'rows': [[text(v) for v in r] for r in rows]})
with open(sys.argv[2], 'w') as f:
    f.write('{"tables":' + json.dumps(out['tables'], ensure_ascii=False, separators=(',', ':')) + ',\n"queries":[\n')
    f.write(',\n'.join(json.dumps(x, ensure_ascii=False, separators=(',', ':')) for x in out['queries']) + '\n]}\n')
print(len(out['queries']), 'queries', file=sys.stderr)
