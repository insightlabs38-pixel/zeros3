# real.py Z3 STORE TREE DATA WORK: the released command on real files (gen.py) against DuckDB, and on a typed collection of trips with revisions against SQLite.
import sys, json, subprocess, hashlib, sqlite3, os, time, decimal, datetime as dt
import duckdb
z3, store, tree, data, work = sys.argv[1:6]; os.makedirs(work, exist_ok=True)
D = decimal.Decimal
def v(x):
    if isinstance(x, D): return format(x, 'f')
    if isinstance(x, dt.datetime): s = x.strftime('%Y-%m-%dT%H:%M:%S'); return s + (('.%06d' % x.microsecond).rstrip('0') if x.microsecond else '') + 'Z'
    return x
F = lambda n: {'field': n}
def op(o, *a, **k): return dict({'op': o, 'args': [x if isinstance(x, dict) else {'value': x} for x in a]}, **k)
def ask(frm, sel, where, **k):
    q = {'version': 1, 'from': frm, 'select': sel, **k}
    if where: q['where'] = where
    at = time.time(); p = subprocess.run([z3, 'relation', 'run', '-store', store, '-stats', '-'], input=json.dumps(q).encode(), capture_output=True); at = time.time() - at
    if p.returncode: sys.exit(p.stderr.decode())
    return p.stdout.decode().splitlines(), json.loads(p.stderr), at
L, T = {'kind': 'tree', 'id': tree, 'path': 'tpch/lineitem.parquet'}, {'kind': 'tree', 'id': tree, 'path': 'taxi'}
rev = op('mul', F('l_extendedprice'), op('sub', 1, F('l_discount')))
jobs = [
 ('TPC-H Q6, its rows', L, ['l_orderkey', {'name': 'r', 'expr': op('mul', F('l_extendedprice'), F('l_discount'))}], op('and', op('ge', F('l_shipdate'), '1994-01-01'), op('lt', F('l_shipdate'), '1995-01-01'), op('ge', F('l_discount'), .05), op('le', F('l_discount'), .07), op('lt', F('l_quantity'), 24)),
  "SELECT l_orderkey, l_extendedprice*l_discount FROM lineitem WHERE l_shipdate >= DATE '1994-01-01' AND l_shipdate < DATE '1995-01-01' AND l_discount BETWEEN .05 AND .07 AND l_quantity < 24 ORDER BY l_orderkey, l_linenumber"),
 ('TPC-H Q1, what it sums', L, ['l_returnflag', 'l_linestatus', {'name': 'd', 'expr': rev}, {'name': 'c', 'expr': op('mul', rev, op('add', 1, F('l_tax')))}], op('le', F('l_shipdate'), '1998-09-02'),
  "SELECT l_returnflag, l_linestatus, l_extendedprice*(1-l_discount), l_extendedprice*(1-l_discount)*(1+l_tax) FROM lineitem WHERE l_shipdate <= DATE '1998-09-02' ORDER BY l_orderkey, l_linenumber"),
 ('TPC-H Q12, its filter and cases', L, ['l_orderkey', {'name': 'm', 'expr': op('if', op('eq', F('l_shipmode'), 'MAIL'), 1, 0)}], op('and', op('in', F('l_shipmode'), 'MAIL', 'SHIP'), op('lt', F('l_commitdate'), F('l_receiptdate')), op('lt', F('l_shipdate'), F('l_commitdate')), op('ge', F('l_receiptdate'), '1994-01-01'), op('lt', F('l_receiptdate'), '1995-01-01')),
  "SELECT l_orderkey, CASE WHEN l_shipmode='MAIL' THEN 1 ELSE 0 END FROM lineitem WHERE l_shipmode IN ('MAIL','SHIP') AND l_commitdate < l_receiptdate AND l_shipdate < l_commitdate AND l_receiptdate >= DATE '1994-01-01' AND l_receiptdate < DATE '1995-01-01' ORDER BY l_orderkey, l_linenumber"),
 ('lineitem, comments', L, ['l_orderkey', 'l_comment'], op('and', op('contains', F('l_comment'), 'furiously'), op('not', op('prefix', F('l_comment'), 'f'))), "SELECT l_orderkey, l_comment FROM lineitem WHERE contains(l_comment,'furiously') AND NOT starts_with(l_comment,'f') ORDER BY l_orderkey, l_linenumber"),
 ('trips of July 2023, odd ones', dict(T, path='taxi/yellow_tripdata_2023-07.parquet'), ['tpep_pickup_datetime', 'trip_distance', 'passenger_count', {'name': 's', 'expr': op('sub', F('tpep_dropoff_datetime'), F('tpep_pickup_datetime'))}, {'name': 'x', 'expr': op('div', F('total_amount'), F('trip_distance'))}],
  op('and', op('gt', F('trip_distance'), 0), op('or', op('is_null', F('passenger_count')), op('gt', F('total_amount'), 200), op('lt', F('tpep_dropoff_datetime'), F('tpep_pickup_datetime')))),
  "SELECT tpep_pickup_datetime, trip_distance, passenger_count, epoch_us(tpep_dropoff_datetime)-epoch_us(tpep_pickup_datetime), total_amount/trip_distance FROM y23 WHERE trip_distance > 0 AND (passenger_count IS NULL OR total_amount > 200 OR tpep_dropoff_datetime < tpep_pickup_datetime) ORDER BY file_row_number"),
 ('all trips of January 2024', dict(T, path='taxi/yellow_tripdata_2024-01.parquet'), ['VendorID', 'store_and_fwd_flag', 'congestion_surcharge', 'PULocationID'], None, "SELECT VendorID, store_and_fwd_flag, congestion_surcharge, PULocationID FROM y24 ORDER BY file_row_number"),
]
con = duckdb.connect()
con.execute(f"CREATE VIEW lineitem AS FROM '{data}/tpch/lineitem.parquet'")
for n, f in ('y23', 'yellow_tripdata_2023-07'), ('y24', 'yellow_tripdata_2024-01'): con.execute(f"CREATE VIEW {n} AS FROM read_parquet('{data}/taxi/{f}.parquet', file_row_number=true)")
same = True
for name, frm, sel, where, sql in jobs if 'typed' not in sys.argv[6:] else []:
    lines, st, at = ask(frm, sel, where)
    a, b = hashlib.sha256(), hashlib.sha256(); n = 0
    for l in lines: a.update(json.dumps(list(json.loads(l).values())).encode())
    for r in con.execute(sql).fetchall(): n += 1; b.update(json.dumps([v(x) for x in r]).encode())
    ok = a.digest() == b.digest(); same &= ok; s = st['stats']
    print(f"{'same' if ok else 'DIFFERENT'}: {name}: {len(lines)} rows (DuckDB {n}), {at:.2f} s with printing; {s['bytes_read']/1e6:.1f} MB read, {s['bytes_decoded']/1e6:.1f} decoded, {s['pages']} pages, {s['pages_skipped']} passed over")
# A typed collection: green trips of a month, then revisions; each generation stays what it was.
def run(*a, inp=None):
    p = subprocess.run([z3, *a, '-store', store], input=inp, capture_output=True)
    if p.returncode: sys.exit(f'{a}: {p.stderr.decode()}')
    return p.stdout
con.execute(f"CREATE TABLE g AS SELECT file_row_number n, VendorID v, lpep_pickup_datetime t, trip_distance d, CAST(round(total_amount,2) AS DECIMAL(10,2)) m, store_and_fwd_flag f, passenger_count p FROM read_parquet('{data}/taxi/green_tripdata_2024-01.parquet', file_row_number=true)")
schema = {'key': ['n'], 'fields': [{'name': 'n', 'type': 'int64'}, {'name': 'v', 'type': 'int32'}, {'name': 't', 'type': 'timestamp'}, {'name': 'd', 'type': 'float64'}, {'name': 'm', 'type': 'decimal(10,2)'}, {'name': 'f', 'type': 'text', 'nullable': True}, {'name': 'p', 'type': 'int64', 'nullable': True}]}
json.dump(schema, open(work + '/schema.json', 'w')); rid = json.loads(run('typed', 'create', work + '/schema.json')); rid = rid.get('root', rid)['id']
lite = sqlite3.connect(':memory:'); lite.execute('CREATE TABLE g (gen, n, v, t, d, m, f, p)'); gens = []
def rows(): return [[v(x) for x in r] for r in con.execute('SELECT * FROM g ORDER BY n').fetchall()]
def load(l, kind):
    with open(work + '/rows.jsonl', 'w') as f:
        for r in l: f.write(json.dumps(dict(zip('n v t d m f p'.split(), r)) if kind == 'load' else {'op': 'put', 'row': dict(zip('n v t d m f p'.split(), r))}) + '\n')
    run('typed', kind, rid, work + '/rows.jsonl', *(['-batch', '100000'] if kind == 'load' else []))
    g = json.loads(run('typed', 'schema', rid)); gens.append(g.get('root', g)['generation'])
    lite.executemany('INSERT INTO g VALUES (?,?,?,?,?,?,?,?)', [[gens[-1], *r[:4], round(float(r[4]) * 100) if r[4] is not None else None, *r[5:]] for r in rows()])
load(rows(), 'load')
for k in range(3):
    con.execute(f"UPDATE g SET m = m + {k + 1}.25, f = CASE WHEN n % 3 = 0 THEN NULL ELSE 'R{k}' END WHERE n % 997 = {k}"); load([[v(x) for x in r] for r in con.execute(f'SELECT * FROM g WHERE n % 997 = {k}').fetchall()], 'batch')
n = 0
for g in gens:
    for where, sql in [(op('and', op('ge', F('n'), 20000), op('lt', F('n'), 21000), op('is_present', F('p'))), 'n >= 20000 AND n < 21000 AND p IS NOT NULL'), (op('or', op('prefix', F('f'), 'R'), op('gt', F('m'), 150)), "substr(f,1,1) = 'R' OR m > 15000"),
                       (op('and', op('not', op('eq', F('f'), 'N')), op('lt', F('t'), '2024-01-10')), "NOT f = 'N' AND t < '2024-01-10'"), (op('gt', op('add', F('v'), F('p')), 6), 'v + p > 6'), (op('ge', op('mul', F('d'), 2.0), 40.5), 'd * 2.0 >= 40.5')]:
        lines, st, at = ask({'kind': 'records', 'id': rid, 'generation': g}, ['n', 'v', 't', 'd', 'f', 'p', {'name': 'c', 'expr': op('cast', op('mul', F('m'), 100), to='int64')}], where)
        want = lite.execute(f'SELECT n, v, t, d, f, p, m FROM g WHERE gen = {g} AND ({sql}) ORDER BY n').fetchall()
        got = [tuple(json.loads(l).values()) for l in lines]
        if got != want: same = False; print('DIFFERENT', g, sql, len(got), len(want), got[:1], want[:1])
        n += 1
print(f'typed trips, {len(gens)} generations: {n} requests {"same as SQLite " + sqlite3.sqlite_version if same else "DIFFERENT"}')
sys.exit(not same)
