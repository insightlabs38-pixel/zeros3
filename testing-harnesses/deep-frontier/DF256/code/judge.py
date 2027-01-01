# judge.py Z3 WORKDIR SEED N: random relations requests against DuckDB on the same Parquet files. Rows, order and values must be equal,
# for several batch sizes, workers and ways to leave out row groups. Where the semantics differ on purpose, the SQL says ours (see README).
import sys, json, random, subprocess, os, math, base64, struct, datetime as dt, decimal
from concurrent.futures import ThreadPoolExecutor
import duckdb, pyarrow as pa, pyarrow.parquet as pq
z3, work, seed, N = sys.argv[1], sys.argv[2], int(sys.argv[3]), int(sys.argv[4])
R = random.Random(seed); D = decimal.Decimal; decimal.getcontext().prec = 60
os.makedirs(work + '/in', exist_ok=True)
def files():
    combos = []
    for codec in ['NONE', 'SNAPPY', 'GZIP', 'BROTLI', 'ZSTD', 'LZ4']:
        for ver in ['1.0', '2.0']: combos.append((codec, ver))
    for k, (codec, ver) in enumerate(combos):
        n = R.choice([1, 777, 5000, 9000]); nul = R.choice([0, .02, .5, 1]); skew = R.random() < .5
        def col(f, no=False): return [None if not no and R.random() < nul else f(i) for i in range(n)]
        words = [''.join(R.choice('abcdeéß𝄞 _%') for _ in range(R.choice([0, 1, 3, 8, 40]))) for _ in range(30)]
        us0 = 1700000000000000
        c = {
          'id': pa.array(list(range(n)), pa.int64()),
          'a': pa.array(col(lambda i: R.randint(-5, 5) if skew else R.randint(-2**31, 2**31 - 1)), pa.int32()),
          'b': pa.array(col(lambda i: R.randint(-1000, 1000)), pa.int64()),
          'big': pa.array(col(lambda i: R.choice([2**63 - 1, -2**63, 0, 1, -1, R.randint(-2**62, 2**62)])), pa.int64()),
          'u': pa.array(col(lambda i: R.choice([0, 2**32 - 1, R.randint(0, 9)])), pa.uint32()),
          'ub': pa.array(col(lambda i: R.choice([0, 2**64 - 1, 2**63, R.randint(0, 9)])), pa.uint64()),
          's8': pa.array(col(lambda i: R.randint(-128, 127)), pa.int8()),
          't': pa.array(col(lambda i: R.random() < .3), pa.bool_()),
          'f': pa.array(col(lambda i: R.choice([0.0, -0.0, math.nan, math.inf, -math.inf, R.gauss(0, 10), float(R.randint(-9, 9))])), pa.float64()),
          'f4': pa.array(col(lambda i: R.choice([0.5, math.nan, struct.unpack('f', struct.pack('f', R.gauss(0, 3)))[0]])), pa.float32()),
          's': pa.array(col(lambda i: R.choice(words)), pa.string()),
          'w': pa.array(col(lambda i: ''.join(R.choice('abcxyz') for _ in range(R.choice([2, 5, 9, 300 if R.random() < .05 else 4])))), pa.string()),
          'x': pa.array(col(lambda i: bytes(R.randrange(256) for _ in range(R.randint(0, 6)))), pa.binary()),
          'fx': pa.array(col(lambda i: bytes(R.randrange(3) for _ in range(5))), pa.binary(5)),
          'd2': pa.array(col(lambda i: D(R.randint(-10**8, 10**8)).scaleb(-2)), pa.decimal128(9, 2)),
          'd4': pa.array(col(lambda i: D(R.randint(-10**17, 10**17)).scaleb(-4)), pa.decimal128(18, 4)),
          'd6': pa.array(col(lambda i: D(R.randint(-10**29, 10**29)).scaleb(-6)), pa.decimal128(30, 6)),
          'day': pa.array(col(lambda i: dt.date(2023, 1, 1) + dt.timedelta(days=R.randint(-400, 400))), pa.date32()),
          'ms': pa.array(col(lambda i: 1700000000000 + R.randint(-10**9, 10**9)), pa.timestamp('ms')),
          'us': pa.array(col(lambda i: us0 + R.randint(-10**12, 10**12)), pa.timestamp('us')),
          'ns': pa.array(col(lambda i: 1000 * (us0 + R.randint(-10**12, 10**12))), pa.timestamp('ns')),
          'st': pa.array([None if R.random() < nul / 2 else {'p': None if R.random() < nul else R.randint(0, 9), 'q': {'r': R.choice(words)}} for i in range(n)], pa.struct([('p', pa.int32()), ('q', pa.struct([('r', pa.string())]))])),
          'li': pa.array([[1, 2]] * n, pa.list_(pa.int32())),
        }
        enc = None; dic = R.choice([True, False, ['a', 's', 'd2', 'us']])
        if dic is False: enc = {'a': R.choice(['DELTA_BINARY_PACKED', 'BYTE_STREAM_SPLIT', 'PLAIN']), 'b': 'DELTA_BINARY_PACKED', 'f': R.choice(['BYTE_STREAM_SPLIT', 'PLAIN']), 's': R.choice(['DELTA_BYTE_ARRAY', 'DELTA_LENGTH_BYTE_ARRAY']), 'w': 'DELTA_BYTE_ARRAY', 'fx': 'DELTA_BYTE_ARRAY', 't': R.choice(['RLE', 'PLAIN'])}
        pq.write_table(pa.table(c), f'{work}/in/f{k:02d}.parquet', compression=codec, data_page_version=ver, use_dictionary=dic, column_encoding=enc, version='2.6',
            row_group_size=R.choice([500, 3000, 10**6]), data_page_size=R.choice([200, 5000, 2**20]), dictionary_pagesize_limit=R.choice([300, 2**20]), write_page_checksum=R.random() < .5,
            store_decimal_as_integer=R.random() < .5, write_batch_size=R.choice([64, 1024]), use_deprecated_int96_timestamps=R.random() < .2)
    return len(combos)
nf = files()
subprocess.run(['rm', '-rf', work + '/st']); tree = json.loads(subprocess.run([z3, 'tree', 'import', '-store', work + '/st', work + '/in'], check=True, capture_output=True).stdout)['root']['tree']
stores = []
for i in range(4): subprocess.run(['rm', '-rf', f'{work}/st{i}']); subprocess.run(['cp', '-r', work + '/st', f'{work}/st{i}'], check=True); stores.append(f'{work}/st{i}') # one process a store

# ---- expressions: (request, SQL, type)
F = {'id': 'i', 'a': 'i', 'b': 'i', 's8': 'i', 'u': 'i', 'big': 'big', 'ub': 'ub', 't': 't', 'f': 'f', 'f4': 'f', 's': 's', 'w': 's', 'x': 'x', 'fx': 'x', 'd2': 'd2', 'd4': 'd4', 'd6': 'd6',
     'day': 'ts', 'ms': 'ts', 'us': 'ts', 'ns': 'ts', 'st.p': 'i', 'st.q.r': 's'}
SQLNAME = {'st.p': 'st.p', 'st.q.r': 'st.q.r'}
def q(s): return "'" + s.replace("'", "''") + "'"
def field(kinds):
    n = R.choice([k for k, v in F.items() if v in kinds]); s = SQLNAME.get(n, '"' + n + '"')
    if F[n] == 'i': s = f'CAST({s} AS BIGINT)'
    if F[n] == 'f': s = f'CAST({s} AS DOUBLE)'
    if F[n] == 'ts': s = f'CAST({s} AS TIMESTAMP)'
    if n == 'f4': return {'op': 'cast', 'args': [{'field': n}], 'to': 'float64'}, s, 'f' # a float32 is printed shorter
    return {'field': n}, s, F[n]
def lit(k):
    if k == 'i': v = R.choice([0, 1, -1, 5, 100, R.randint(-1000, 1000), R.randint(-2**31, 2**31)]); return {'value': v}, f'CAST({v} AS BIGINT)'
    if k == 'big': v = R.choice([2**63 - 1, -2**63, 0, 1]); return {'value': v}, f'CAST({v} AS BIGINT)'
    if k == 'ub': v = R.choice([2**64 - 1, 0, 2**63, 3]); return {'value': v}, f'CAST({v} AS UBIGINT)'
    if k == 'f':
        v = R.choice([0.0, 1.5, -3.25, round(R.gauss(0, 10), 2), 'NaN', 'Infinity']); return {'value': v}, (f"CAST('{v}' AS DOUBLE)" if isinstance(v, str) else f'CAST({v!r} AS DOUBLE)')
    if k in ('d2', 'd4', 'd6'): v = str(D(R.randint(-10**8, 10**8)).scaleb(-2)); return {'value': float(v) if R.random() < .5 and len(v) < 15 else v}, f'CAST({v} AS DECIMAL(18,2))'
    if k == 's': v = R.choice(['', 'a', 'abc', 'é', 'x', 'cab', 'zz%']); return {'value': v}, q(v)
    if k == 'x': v = bytes(R.randrange(3) for _ in range(R.randint(0, 3))); return {'value': base64.b64encode(v).decode()}, "'" + ''.join('\\x%02x' % b for b in v) + "'::BLOB"
    if k == 'ts': v = R.choice(['2023-01-01', '2023-11-14T22:13:20Z', '2023-11-10 01:02:03.000004']); return {'value': v}, f"TIMESTAMP '{v.replace('T', ' ').replace('Z', '')}'"
    if k == 't': v = R.random() < .5; return {'value': v}, str(v).upper()
def num(d):  # an int64 that cannot overflow
    if d == 0 or R.random() < .3: return field(['i'])[:2] if R.random() < .7 else lit('i')
    o = R.choice(['add', 'sub', 'mul', 'neg', 'abs', 'div', 'mod', 'if', 'coalesce', 'bytes'])
    if o == 'bytes': e, s, _ = field(['s']); return {'op': 'bytes', 'args': [e]}, f'CAST(strlen({s}) AS BIGINT)'
    a, sa = num(d - 1)
    if o in ('neg', 'abs'): return {'op': o, 'args': [a]}, f'(-({sa}))' if o == 'neg' else f'abs({sa})'
    if o in ('div', 'mod'): k = R.choice([-7, -1, 2, 13]); return {'op': o, 'args': [a, {'value': k}]}, f"({sa} {'//' if o == 'div' else '%'} ({k}))"
    b, sb = num(0) if o == 'mul' else num(d - 1)
    if o == 'mul': a, sa = num(0)
    if o == 'if': c, sc = cond(d - 1); return {'op': 'if', 'args': [c, a, b]}, f'(CASE WHEN {sc} THEN {sa} ELSE {sb} END)'
    if o == 'coalesce': return {'op': o, 'args': [a, b]}, f'coalesce({sa},{sb})'
    return {'op': o, 'args': [a, b]}, f"({sa} {dict(add='+', sub='-', mul='*')[o]} {sb})"
def dec():
    a, sa, k = field(['d2', 'd4']); b, sb, _ = field(['d2'])
    if k == 'd4': sa = f'CAST({sa} AS DECIMAL(28,4))' # DuckDB multiplies in 64 bits else, and fails
    o = R.choice(['add', 'sub', 'mul']); return {'op': o, 'args': [a, b]}, f"({sa} {dict(add='+', sub='-', mul='*')[o]} {sb})"
def flt(d):
    if d == 0: return field(['f'])[:2]
    o = R.choice(['add', 'sub', 'mul', 'neg', 'cast', 'castd'])
    if o == 'cast': a, s = num(d - 1); return {'op': 'cast', 'args': [a], 'to': 'float64'}, f'CAST({s} AS DOUBLE)'
    if o == 'castd': a, s, _ = field(['d2']); return {'op': 'cast', 'args': [a], 'to': 'float64'}, f'CAST({s} AS DOUBLE)'
    a, sa = flt(d - 1)
    if o == 'neg': return {'op': o, 'args': [a]}, f'(-{sa})'
    b, sb = flt(d - 1); return {'op': o, 'args': [a, b]}, f"({sa} {dict(add='+', sub='-', mul='*')[o]} {sb})"
CMP = dict(eq='=', ne='<>', lt='<', le='<=', gt='>', ge='>=')
def cond(d):
    if d > 0 and R.random() < .5:
        o = R.choice(['and', 'or', 'not'])
        if o == 'not': e, s = cond(d - 1); return {'op': o, 'args': [e]}, f'(NOT {s})'
        l = [cond(d - 1) for _ in range(R.choice([2, 2, 3]))]; return {'op': o, 'args': [e for e, _ in l]}, '(' + f' {o.upper()} '.join(s for _, s in l) + ')'
    r = R.random(); k = R.choice(['i', 'i', 'big', 'ub', 'f', 's', 's', 'x', 'd2', 'd4', 'd6', 'ts', 't'])
    e, s, _ = field([k])
    if r < .12: o = R.choice(['is_null', 'is_present']); return {'op': o, 'args': [e]}, f"({s} IS {'' if o == 'is_null' else 'NOT '}NULL)"
    if r < .3:
        l = [lit(k) for _ in range(R.randint(1, 4))]
        if R.random() < .15: l.append(({'value': None}, 'NULL'))
        return {'op': 'in', 'args': [e] + [x for x, _ in l]}, f"({s} IN ({', '.join(y for _, y in l)}))"
    if k == 's' and r < .6:
        o = R.choice(['prefix', 'suffix', 'contains']); v = R.choice(['a', 'ab', 'é', '', 'xyz', '%'])
        return {'op': o, 'args': [e, {'value': v}]}, f"({dict(prefix='starts_with', suffix='ends_with', contains='contains')[o]}({s}, {q(v)}))"
    o = R.choice(list(CMP))
    if r < .7:
        f, t = lit(k)
        if R.random() < .2: return {'op': o, 'args': [f, e]}, f'({t} {CMP[o]} {s})'
    elif k == 'i' and r < .85: e, s = num(2); f, t = num(1)
    elif k == 'f': e, s = flt(2); f, t = flt(1)
    elif k in ('d2', 'd4') and r < .9: e, s = dec(); f, t = lit('d2')
    else: f, t, _ = field([k])
    return {'op': o, 'args': [e, f]}, f'({s} {CMP[o]} {t})'
def show(v, name):
    if v is None: return None
    if isinstance(v, float): return 'NaN' if v != v else v
    if isinstance(v, D): return format(v, 'f')
    if isinstance(v, (bytes, bytearray)): return base64.b64encode(v).decode()
    if isinstance(v, dt.datetime): s = v.strftime('%Y-%m-%dT%H:%M:%S'); return s + (('.%06d' % v.microsecond).rstrip('0') if v.microsecond else '') + 'Z'
    return v
def ours(v):
    if v == 'Infinity': return math.inf
    if v == '-Infinity': return -math.inf
    return v
def run(i, job):
    store = stores.pop()
    try: return compare(i, job, store)
    except duckdb.Error as e: return f'#{i} DuckDB: {e}\n{job[2]}'
    finally: stores.append(store)
def compare(i, job, store):
    k, req, sql = job; con = duckdb.connect(); con.execute('SET threads=1')
    con.execute(f"CREATE TABLE t AS FROM read_parquet({q(f'{work}/in/f{k:02d}.parquet')})") # a table: DuckDB's own use of footers loses rows with NaN
    try: want = [[show(v, '') for v in r] for r in con.execute(sql).fetchall()]
    except duckdb.OutOfRangeException: want = None # then ours has to fail, too
    for var in range(3):
        rr = random.Random(seed * 1000 + i * 10 + var); r = dict(req, version=1, **{'from': {'kind': 'tree', 'id': tree, 'path': f'f{k:02d}.parquet'}}, batch=rr.choice([1, 7, 100, 1024, 5000]), workers=rr.choice([1, 1, 2, 5]), facts=rr.choice(['', 'make', 'statistics', 'none']))
        p = subprocess.run([z3, 'relation', 'run', '-store', store, '-'], input=json.dumps(r).encode(), capture_output=True)
        if want is None and p.returncode and b'an expression has no value' in p.stderr: continue
        if want is None: return f'#{i} has an answer, and DuckDB an overflow\n{sql}'
        if p.returncode: return f'#{i} failed: {p.stderr.decode()[:300]}\n{json.dumps(r)}\n{sql}'
        got = [[ours(v) for v in json.loads(l).values()] for l in p.stdout.decode().splitlines()]
        if len(got) != len(want): return f'#{i} {len(got)} rows for {len(want)}\n{json.dumps(r)}\n{sql}'
        for a, b in zip(got, want):
            if a != b: return f'#{i} {a} for {b}\n{json.dumps(r)}\n{sql}'
    return len(want or [])
jobs = []
for i in range(N):
    sel, out = [], []
    for c in range(R.randint(1, 4)):
        e, s = R.choice([lambda: field(list(set(F.values())))[:2], lambda: num(2), lambda: flt(2), dec, lambda: cond(1)])()
        sel.append({'name': f'c{c}', 'expr': e}); out.append(s)
    sel.append({'name': 'n', 'expr': {'field': 'id'}}); out.append('id')
    e, s = cond(3); req = {'select': sel, 'where': e}; sql = f"SELECT {', '.join(out)} FROM t WHERE {s} ORDER BY id"
    if R.random() < .2: k = R.randint(1, 50); req['limit'] = k; sql += f' LIMIT {k}'
    jobs.append((R.randrange(nf), req, sql))
rows = bad = 0
with ThreadPoolExecutor(4) as ex:
    for r in ex.map(lambda x: run(*x), enumerate(jobs)):
        if isinstance(r, int): rows += r
        else:
            bad += 1
            if bad <= 3: print(r)
print(f'seed {seed}: {N} requests, 3 ways each, {rows} rows in the answers, {bad} differ')
