#!/usr/bin/env python3
"""F38 database/columnar history generator (lab only; pinned venv: pyarrow 26.0.1, duckdb 2.0.1, polars 2.2.0,
rocksdict 0.3.29). Authentic values from public Hugging Face parquet; GENERATED edit schedules (labelled as such).
Usage: gen38.py DATA FAMILY. Writes DATA/raw/FAMILY/vN.* and DATA/FAMILY.tsv (key, vi, vN, sha256, size, path).
Never executes database content; SQLite files are produced by the stdlib sqlite3 module from our own SQL."""
import hashlib, os, random, shutil, sqlite3, sys, urllib.request, json, glob
SRC = {'imdb': 'https://huggingface.co/api/datasets/stanfordnlp/imdb/parquet/plain_text/train/0.parquet',
       'agnews': 'https://huggingface.co/api/datasets/fancyzhx/ag_news/parquet/default/train/0.parquet',
       'squad': 'https://huggingface.co/api/datasets/rajpurkar/squad/parquet/plain_text/train/0.parquet',
       'gsm8k': 'https://huggingface.co/api/datasets/openai/gsm8k/parquet/main/train/0.parquet'}

def src(data, name):
    import pyarrow.parquet as pq
    p = os.path.join(data, 'raw', 'src-' + name + '.parquet')
    os.makedirs(os.path.dirname(p), exist_ok=True)
    if not os.path.exists(p):
        urllib.request.urlretrieve(SRC[name], p + '.part'); os.rename(p + '.part', p)
    t = pq.read_table(p)
    cols = t.column_names
    return cols, [list(r) for r in zip(*[t.column(c).to_pylist() for c in cols])]

def textcol(cols, rows):
    return max((i for i in range(len(cols)) if isinstance(rows[0][i], str)), key=lambda i: len(rows[0][i] or ''))

def evolve(rng, rows, pool, ti, v, upd=200, dele=500, ins=100):
    out = [r[:] for r in rows]
    for _ in range(max(1, len(out) // upd)):
        i = rng.randrange(len(out)); out[i][ti] = out[i][ti] + f' [edit v{v}]'
    for _ in range(max(1, len(out) // dele)):
        del out[rng.randrange(len(out))]
    for _ in range(max(1, len(out) // ins)):
        out.insert(rng.randrange(len(out) + 1), pool[rng.randrange(len(pool))][:])
    return out

def record(out, key, v, p):
    b = open(p, 'rb').read()
    out.append((key, v, f'v{v}', hashlib.sha256(b).hexdigest(), len(b), os.path.abspath(p)))
    print(key, v, len(b), flush=True)

# ---------------- SQLite (generated workloads on authentic values) ----------------
def sqlite_family(data, fam, rd, out, dsname, nrows, nver, seed, events, page_size=4096, without_rowid=False, autovac=0):
    rng = random.Random(seed)
    cols, rows = src(data, dsname)
    rows = rows[:nrows]
    # post-freeze generator fix (F38): nested values (SQuAD answers) are stored as JSON text
    rows = [[json.dumps(x, sort_keys=True, default=str) if isinstance(x, (dict, list)) else x for x in r] for r in rows]
    pool = rows
    ti = textcol(cols, rows)
    livep = os.path.join(rd, 'live.sqlite')
    for f in glob.glob(livep + '*'): os.remove(f)
    db = sqlite3.connect(livep, isolation_level=None)
    db.execute(f'pragma page_size={page_size}'); db.execute(f'pragma auto_vacuum={autovac}')
    db.execute('pragma journal_mode=delete')
    cl = ', '.join(f'c{i}' for i in range(len(cols)))
    if without_rowid:
        db.execute(f'create table t(id integer primary key, {cl}) without rowid')
    else:
        db.execute(f'create table t(id integer primary key, {cl})')
    ph = ','.join('?' * (len(cols) + 1))
    db.execute('begin'); db.executemany(f'insert into t(id, {cl}) values ({ph})', [(i + 1, *r) for i, r in enumerate(rows)]); db.execute('commit')
    db.execute(f'create index ix on t(c{ti})')
    nid = len(rows)
    for v in range(nver):
        if v:
            n = db.execute('select count(*) from t').fetchone()[0]
            ids = [r[0] for r in db.execute('select id from t')]
            db.execute('begin')
            for _ in range(max(1, n // 200)):
                db.execute(f'update t set c{ti} = c{ti} || ? where id = ?', (f' [edit v{v}]', rng.choice(ids)))
            for _ in range(max(1, n // 500)):
                db.execute('delete from t where id = ?', (rng.choice(ids),))
            for _ in range(max(1, n // 100)):
                nid += 1; r = pool[rng.randrange(len(pool))]
                db.execute(f'insert into t(id, {cl}) values ({ph})', (nid, *r))
            db.execute('commit')
            ev = events.get(v)
            if ev == 'vacuum':
                db.execute('vacuum')
            elif ev and ev.startswith('pagesize'):
                db.execute(f'pragma page_size={int(ev[8:])}'); db.execute('vacuum')
            elif ev == 'bulkdelete':  # free-page creation, later reused by inserts
                db.execute('delete from t where id % 7 = 3')
        p = os.path.join(rd, f'v{v}.sqlite')
        shutil.copyfile(livep, p)
        record(out, 'data.sqlite', v, p)
    db.close()

# ---------------- RocksDB SST (genuine compaction outputs) ----------------
def sst_family(data, fam, rd, out, dsname, nrows, nver, seed, comp='snappy', restart=16, block=4096, edits=(200, 500, 100), universal=False, layout=None):
    import rocksdict as R
    rng = random.Random(seed)
    cols, rows = src(data, dsname)
    rows = rows[:nrows]; ti = textcol(cols, rows)
    dbp = os.path.join(rd, 'db')
    shutil.rmtree(dbp, ignore_errors=True)
    def opts(comp, restart, block):
        o = R.Options(raw_mode=True); o.create_if_missing(True)
        bo = R.BlockBasedOptions(); bo.set_block_restart_interval(restart); bo.set_block_size(block)
        o.set_block_based_table_factory(bo)
        o.set_compression_type({'snappy': R.DBCompressionType.snappy(), 'zstd': R.DBCompressionType.zstd(),
                                'lz4': R.DBCompressionType.lz4(), 'none': R.DBCompressionType.none()}[comp])
        o.set_target_file_size_base(1 << 30)
        if universal: o.set_compaction_style(R.DBCompactionStyle.universal())
        return o
    db = R.Rdict(dbp, options=opts(comp, restart, block))
    keys = {}
    def put(i, r):
        k = f'rec:{i:09d}'.encode(); val = json.dumps(r, ensure_ascii=False, sort_keys=True).encode()
        db.put(k, val); keys[i] = r
    for i, r in enumerate(rows): put(i, r)
    nid = len(rows)
    for v in range(nver):
        if v:
            ids = sorted(keys)
            for _ in range(max(1, len(ids) // edits[0])):
                i = rng.choice(ids); r = keys[i][:]; r[ti] = (r[ti] or '') + f' [edit v{v}]'; put(i, r)
            for _ in range(max(1, len(ids) // edits[1])):
                i = rng.choice(ids)
                if i in keys: db.delete(f'rec:{i:09d}'.encode()); del keys[i]
            for _ in range(max(1, len(ids) // edits[2])):
                put(nid, rows[rng.randrange(len(rows))]); nid += 1
        lay = (layout or {}).get(v)
        if lay:  # migrate to a new table configuration: copy every live record into a fresh DB with the new options
            comp, restart, block = lay.get('comp', comp), lay.get('restart', restart), lay.get('block', block)
            db.flush(); dbp2 = dbp + f'.v{v}'
            shutil.rmtree(dbp2, ignore_errors=True)
            nd = R.Rdict(dbp2, options=opts(comp, restart, block))
            for k, val in db.items(): nd.put(k, val)
            db.close(); db = nd; dbp = dbp2
        db.flush(); db.compact_range(None, None)
        live = sorted(glob.glob(os.path.join(dbp, '*.sst')))
        for j, f in enumerate(live):
            p = os.path.join(rd, f'v{v}.{j}.sst'); shutil.copyfile(f, p)
            record(out, f'table{j}.sst', v, p)
    db.close()

# ---------------- Parquet (several writers) ----------------
def pq_family(data, fam, rd, out, dsname, nrows, nver, seed, writer, codec, rgs=4096, layout=None):
    import pyarrow as pa, pyarrow.parquet as pq
    rng = random.Random(seed)
    cols, rows = src(data, dsname)
    rows = rows[:nrows]; pool = rows; ti = textcol(cols, rows)
    for v in range(nver):
        if v: rows = evolve(rng, rows, pool, ti, v)
        p = os.path.join(rd, f'v{v}.parquet')
        tab = pa.table({c: [r[i] for r in rows] for i, c in enumerate(cols)})
        lay = (layout or {}).get(v, {})
        if writer == 'arrow':
            pq.write_table(tab, p, compression=lay.get('codec', codec), row_group_size=lay.get('rgs', rgs),
                           use_dictionary=lay.get('dict', True), data_page_version=lay.get('dpv', '1.0'))
        elif writer == 'duckdb':
            import duckdb
            con = duckdb.connect(); con.register('tab', tab)
            con.execute(f"copy (select * from tab) to '{p}' (format parquet, compression {codec}, row_group_size {rgs})"); con.close()
        elif writer == 'polars':
            import polars as pl
            pl.from_arrow(tab).write_parquet(p, compression=codec, row_group_size=rgs)
        record(out, 'data.parquet', v, p)

def rand_family(data, fam, rd, out, seed):
    rng = random.Random(seed)
    for v in range(3):
        p = os.path.join(rd, f'v{v}.bin'); open(p, 'wb').write(rng.randbytes(4 << 20)); record(out, f'r{v}.bin', 0, p)

FAM = {
  # development (generated edit schedules on authentic values)
  'd-sq-upd': lambda d, f, rd, o: sqlite_family(d, f, rd, o, 'imdb', 6000, 6, 3801, {3: 'bulkdelete'}),
  'd-sq-lay': lambda d, f, rd, o: sqlite_family(d, f, rd, o, 'agnews', 30000, 6, 3802, {2: 'vacuum', 4: 'pagesize8192'}),
  'd-sst':    lambda d, f, rd, o: sst_family(d, f, rd, o, 'agnews', 30000, 6, 3803, 'snappy'),
  'd-sst-lay': lambda d, f, rd, o: sst_family(d, f, rd, o, 'agnews', 30000, 6, 3807, 'snappy',
                    layout={2: {'restart': 4}, 3: {'block': 16384}, 4: {'comp': 'none'}, 5: {'comp': 'lz4'}}),
  'd-pq-arrow': lambda d, f, rd, o: pq_family(d, f, rd, o, 'imdb', 12000, 6, 3804, 'arrow', 'snappy'),
  'd-pq-duck':  lambda d, f, rd, o: pq_family(d, f, rd, o, 'imdb', 12000, 6, 3804, 'duckdb', 'zstd'),
  'd-pq-lay':   lambda d, f, rd, o: pq_family(d, f, rd, o, 'agnews', 30000, 6, 3805, 'arrow', 'snappy',
                    layout={2: {'rgs': 8192}, 3: {'dict': False}, 4: {'dpv': '2.0'}, 5: {'codec': 'none'}}),
  'd-rand': lambda d, f, rd, o: rand_family(d, f, rd, o, 3806),
  # held-out (frozen in FROZEN.md before generation; SQuAD values and the polars writer are untouched by dev)
  'h-sq-gen': lambda d, f, rd, o: sqlite_family(d, f, rd, o, 'squad', 20000, 6, 3811, {2: 'bulkdelete', 4: 'vacuum'},
                    page_size=8192, without_rowid=True),
  'h-sst':    lambda d, f, rd, o: sst_family(d, f, rd, o, 'squad', 30000, 6, 3812, 'zstd', restart=8, block=8192),
  'h-pq-polars': lambda d, f, rd, o: pq_family(d, f, rd, o, 'squad', 12000, 6, 3813, 'polars', 'snappy'),
  'h-rand': lambda d, f, rd, o: rand_family(d, f, rd, o, 3814),
}

def main():
    data, fam = sys.argv[1], sys.argv[2]
    rd = os.path.join(data, 'raw', fam); os.makedirs(rd, exist_ok=True)
    out = []
    FAM[fam](data, fam, rd, out)
    with open(os.path.join(data, fam + '.tsv'), 'w') as f:
        for r in out: f.write('\t'.join(map(str, r)) + '\n')
if __name__ == '__main__':
    main()
