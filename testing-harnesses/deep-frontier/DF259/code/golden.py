#!/usr/bin/env python3
"""Writes testdata/df259/golden.json: small tables, queries, and what DuckDB says to them.
usage: golden.py QUERIES.sql TABLES.sql OUTDIR   (one query a line; duckdb 2.0.1). TABLES.sql are queries over t as well, which
is a table of the Parquet files t-0.parquet and t-1.parquet; the answers to those over t-0 alone are kept as "first".
DuckDB is asked with null order and integer division as PostgreSQL has them. Queries that it refuses are listed on standard error."""
import duckdb, json, random, sys, decimal, datetime

random.seed(259)
c = duckdb.connect()
c.execute("set default_null_order='postgres'"); c.execute("set integer_division=true"); c.execute("set timezone='UTC'"); c.execute("set memory_limit='1GB'"); c.execute('set threads=1')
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
def ask(q):
    try: rows = c.execute(q).fetchmany(65)
    except Exception as e:
        print('refused:', q, '|', str(e).split('\n')[0][:100], file=sys.stderr); return None
    if len(rows) > 64:
        print('too long:', q, len(rows), file=sys.stderr); return None
    return [[text(v) for v in r] for r in rows]
def lines(name): return [q.strip() for q in open(name) if q.strip()]
for q in lines(sys.argv[1]):
    if (rows := ask(q)) is not None: out['queries'].append({'sql': q, 'ordered': 'order by' in q.lower().rsplit(')', 1)[-1], 'rows': rows})
c.execute("""create table t as select i::bigint id, case when i % 7 = 3 then null else (i * 7919 % 13)::int end k, case when i % 11 = 5 then null else ((i * 104729) % 200000 - 100000)::decimal(15,2) / 100 end::decimal(15,2) v,
  case when i % 9 = 4 then null else ['x','y','zz','été','red','green','xz'][1 + i * 31 % 7] end s, case when i % 13 = 6 then null else date '2020-01-01' + (i * 37 % 800)::int end d,
  timestamp '2020-01-01 00:00:00' + to_seconds(i * 98765) ts, case when i % 8 = 1 then null else [0.5, -1.25, 1e7, 0.1][1 + i % 4]::double end f, (i::hugeint * 123456789012345678)::decimal(30,5) w, case when i % 6 = 2 then null else i % 3 = 0 end b
  from range(500) r(i)""")
import os
os.makedirs(sys.argv[3], exist_ok=True)
c.execute(f"copy (select * from t where id < 320) to '{sys.argv[3]}/t-0.parquet' (format parquet, compression zstd)")
c.execute(f"copy (select * from t where id >= 320) to '{sys.argv[3]}/t-1.parquet' (format parquet, compression snappy, row_group_size 2048)")
out['tabled'] = []
c.execute('create schema one; create view one.t as select * from main.t where id < 320; create view one.a as from main.a; create view one.c as from main.c')
for q in lines(sys.argv[2]):
    if (rows := ask(q)) is None: continue
    c.execute("set search_path='one'"); first = ask(q); c.execute("set search_path='main'")
    out['tabled'].append({'sql': q, 'ordered': 'order by' in q.lower().rsplit(')', 1)[-1], 'rows': rows, 'first': first})
with open(sys.argv[3] + '/golden.json', 'w') as f:
    f.write('{"tables":' + json.dumps(out['tables'], ensure_ascii=False, separators=(',', ':')) + ',\n"queries":[\n')
    f.write(',\n'.join(json.dumps(x, ensure_ascii=False, separators=(',', ':')) for x in out['queries']) + '\n],\n"tabled":[\n')
    f.write(',\n'.join(json.dumps(x, ensure_ascii=False, separators=(',', ':')) for x in out['tabled']) + '\n]}\n')
print(len(out['queries']), 'queries,', len(out['tabled']), 'over a table', file=sys.stderr)
