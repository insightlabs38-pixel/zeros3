#!/usr/bin/env python3
"""Makes a store with TPC-H: lineitem, orders and partsupp as Iceberg tables of Parquet files, the rest as typed collections.
usage: prep.py ZEROS3 DIR SCALE     DIR gets store/, tpch.db (DuckDB's own copy, the judge), from.txt (arguments for zeros3 sql)"""
import duckdb, json, os, subprocess, sys, time
for k in list(os.environ):
    if k.startswith('AWS_'): del os.environ[k]
z, d, sf = sys.argv[1], sys.argv[2], sys.argv[3]
os.makedirs(d, exist_ok=True); os.chdir(d)
c = duckdb.connect('tpch.db'); c.execute('install tpch; load tpch'); c.execute(f'call dbgen(sf={sf})')
p = subprocess.Popen([z, 'serve', '-store', 'store', '-addr', '127.0.0.1:9259'], stdout=open('server.log', 'w'), stderr=subprocess.STDOUT)
def run(*a, **k):
    r = subprocess.run([z, *a], capture_output=True, text=True, **k)
    if r.returncode: sys.exit(f'{a}: {r.stderr}')
    return r.stdout
E = ['-endpoint', 'http://127.0.0.1:9259']
def s3(method, path, file=None):
    key, sec = 'AKIAZEROS3EXAMPLE01', 'zeros3exampleSecretKeyForM1TestingOnly01' # the defaults of a local server
    a = ['curl', '-s', '--noproxy', '*', '-f', '-X', method, '--aws-sigv4', 'aws:amz:us-east-1:s3', '-u', f'{key}:{sec}', 'http://127.0.0.1:9259' + path]
    if file: a += ['-T', file]
    subprocess.run(a, check=True, stdout=subprocess.DEVNULL)
try:
    for _ in range(50):
        try: s3('PUT', '/in'); break
        except subprocess.CalledProcessError: time.sleep(.2)
    else: sys.exit('the server does not answer: server.log')
    out = {}
    for t in ('lineitem', 'orders', 'partsupp'):
        n = c.execute(f'select count(*) from {t}').fetchone()[0]; parts = 4 if t == 'lineitem' else 2
        for i in range(parts):
            f = f'{t}-{i}.parquet'
            c.execute(f"copy (select * from {t} limit {-(-n // parts)} offset {i * -(-n // parts)}) to '{f}' (format parquet, compression {'zstd' if i % 2 else 'snappy'}, row_group_size 61440)")
            s3('PUT', f'/in/{t}/{f}', f)
        r = json.loads(run('table', 'create', *E, f's3://in/{t}/')); out[t] = r['table']
    for t, key in (('customer', 'c_custkey'), ('supplier', 's_suppkey'), ('part', 'p_partkey'), ('nation', 'n_nationkey'), ('region', 'r_regionkey')):
        cols = c.execute(f'describe {t}').fetchall()
        typ = {'BIGINT': 'int64', 'INTEGER': 'int32', 'VARCHAR': 'text'}
        json.dump({'fields': [{'name': r[0], 'type': typ.get(r[1], r[1].lower()), } for r in cols], 'key': [key]}, open(f'{t}.json', 'w'))
        c.execute(f"copy (select * from {t} order by {key}) to '{t}.csv' (header)")
        id = json.loads(run('typed', 'create', *E, f'{t}.json'))['id']
        run('typed', 'load', *E, id, f'{t}.csv'); out[t] = id
    open('from.txt', 'w').write('\n'.join(f'{k}={v}' for k, v in out.items()) + '\n')
finally:
    p.terminate(); p.wait()
