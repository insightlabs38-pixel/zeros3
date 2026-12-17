#!/usr/bin/env python3
"""DF112 database and key-value histories (lab only; venv: pyarrow 26.0.1, rocksdict 0.3.29 = RocksDB writer).
GENERATED edit schedules (labelled) on authentic values from public Hugging Face parquet. SQLite files are written by
the stdlib sqlite3 module from our own SQL; SST files by RocksDB itself (flushes and its own compactions).
Usage: gen112.py DATA FAMILY -> DATA/raw/FAMILY/... and DATA/FAMILY.tsv (key, vi, vN, sha256, size, path)."""
import hashlib, os, random, shutil, sqlite3, sys, urllib.request, json, glob
SRC = {'imdb': 'https://huggingface.co/api/datasets/stanfordnlp/imdb/parquet/plain_text/train/0.parquet',
       'agnews': 'https://huggingface.co/api/datasets/fancyzhx/ag_news/parquet/default/train/0.parquet',
       'gsm8k': 'https://huggingface.co/api/datasets/openai/gsm8k/parquet/main/train/0.parquet',
       'dbpedia': 'https://huggingface.co/api/datasets/fancyzhx/dbpedia_14/parquet/dbpedia_14/train/0.parquet'}
def src(data, name):
    import pyarrow.parquet as pq
    p = os.path.join(data, 'raw', 'src-' + name + '.parquet'); os.makedirs(os.path.dirname(p), exist_ok=True)
    if not os.path.exists(p):
        urllib.request.urlretrieve(SRC[name], p + '.part'); os.rename(p + '.part', p)
    t = pq.read_table(p); cols = t.column_names
    return cols, [list(r) for r in zip(*[t.column(c).to_pylist() for c in cols])]
def textcol(cols, rows):
    return max((i for i in range(len(cols)) if isinstance(rows[0][i], str)), key=lambda i: len(rows[0][i] or ''))
def record(out, key, v, p):
    b = open(p, 'rb').read(); out.append((key, v, f'v{v}', hashlib.sha256(b).hexdigest(), len(b), os.path.abspath(p))); print(key, v, len(b), flush=True)

def sqlite_family(data, rd, out, ds, nrows, nver, seed, events, page_size=4096, without_rowid=False, autovac=0, upd=200, dele=500, ins=100):
    rng = random.Random(seed); cols, rows = src(data, ds); rows = rows[:nrows]; pool = rows; ti = textcol(cols, rows)
    livep = os.path.join(rd, 'live.sqlite')
    for f in glob.glob(livep + '*'): os.remove(f)
    db = sqlite3.connect(livep, isolation_level=None)
    db.execute(f'pragma page_size={page_size}'); db.execute(f'pragma auto_vacuum={autovac}'); db.execute('pragma journal_mode=delete')
    cl = ', '.join(f'c{i}' for i in range(len(cols))); ph = ','.join('?' * (len(cols) + 1))
    db.execute(f'create table t(id integer primary key, {cl})' + (' without rowid' if without_rowid else ''))
    db.execute('begin'); db.executemany(f'insert into t(id, {cl}) values ({ph})', [(i + 1, *r) for i, r in enumerate(rows)]); db.execute('commit')
    db.execute(f'create index ix on t(c{ti})'); nid = len(rows)
    for v in range(nver):
        if v:
            n = db.execute('select count(*) from t').fetchone()[0]; ids = [r[0] for r in db.execute('select id from t')]
            db.execute('begin')
            for _ in range(max(1, n // upd)):
                db.execute(f'update t set c{ti} = c{ti} || ? where id = ?', (f' [edit v{v}]', rng.choice(ids)))
            for _ in range(max(1, n // dele)):
                db.execute('delete from t where id = ?', (rng.choice(ids),))
            for _ in range(max(1, n // ins)):
                nid += 1; db.execute(f'insert into t(id, {cl}) values ({ph})', (nid, *pool[rng.randrange(len(pool))]))
            db.execute('commit')
            ev = events.get(v)
            if ev == 'vacuum': db.execute('vacuum')
            elif ev and ev.startswith('pagesize'): db.execute(f'pragma page_size={int(ev[8:])}'); db.execute('vacuum')
            elif ev == 'bulkdelete': db.execute('delete from t where id % 7 = 3')
            elif ev == 'incremental': db.execute('pragma incremental_vacuum(200)')
        p = os.path.join(rd, f'v{v}.sqlite'); shutil.copyfile(livep, p); record(out, 'data.sqlite', v, p)
    db.close()

def sst_family(data, rd, out, ds, nrows, nver, seed, comp='snappy', restart=16, block=4096, mode='full', target=1 << 30,
               wbuf=64 << 20, index=None, universal=False, layout=None, edits=(200, 500, 100)):
    """mode full: compact_range after each version, keep every live table under table{j}.sst (F38's shape);
    mode ckpt: RocksDB's own flushes and leveled/universal compactions, each version a checkpoint of the live
    tables keyed by their file name (a new compaction output is a new key, an unchanged table the same bytes)."""
    import rocksdict as R
    rng = random.Random(seed); cols, rows = src(data, ds); rows = rows[:nrows]; ti = textcol(cols, rows)
    dbp = os.path.join(rd, 'db'); shutil.rmtree(dbp, ignore_errors=True)
    def opts(comp, restart, block):
        o = R.Options(raw_mode=True); o.create_if_missing(True)
        bo = R.BlockBasedOptions(); bo.set_block_restart_interval(restart); bo.set_block_size(block)
        if index == 'partitioned':
            bo.set_index_type(R.BlockBasedIndexType.two_level_index_search()); bo.set_partition_filters(True)
            bo.set_bloom_filter(10, False); bo.set_metadata_block_size(4096)
        o.set_block_based_table_factory(bo)
        o.set_compression_type({'snappy': R.DBCompressionType.snappy(), 'zstd': R.DBCompressionType.zstd(),
                                'lz4': R.DBCompressionType.lz4(), 'none': R.DBCompressionType.none()}[comp])
        o.set_target_file_size_base(target); o.set_write_buffer_size(wbuf); o.set_max_bytes_for_level_base(4 * target)
        if universal: o.set_compaction_style(R.DBCompactionStyle.universal())
        return o
    db = R.Rdict(dbp, options=opts(comp, restart, block)); keys = {}
    def put(i, r):
        k = f'rec:{i:09d}'.encode(); db.put(k, json.dumps(r, ensure_ascii=False, sort_keys=True).encode()); keys[i] = r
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
        if lay:
            comp, restart, block = lay.get('comp', comp), lay.get('restart', restart), lay.get('block', block)
            db.flush(); dbp2 = dbp + f'.v{v}'; shutil.rmtree(dbp2, ignore_errors=True)
            nd = R.Rdict(dbp2, options=opts(comp, restart, block))
            for k, val in db.items(): nd.put(k, val)
            db.close(); db = nd; dbp = dbp2
        db.flush()
        if mode == 'full':
            db.compact_range(None, None)
            for j, f in enumerate(sorted(glob.glob(os.path.join(dbp, '*.sst')))):
                p = os.path.join(rd, f'v{v}.{j}.sst'); shutil.copyfile(f, p); record(out, f'table{j}.sst', v, p)
        else:
            import time; time.sleep(1.0)  # let background compactions settle
            for f in sorted(glob.glob(os.path.join(dbp, '*.sst'))):
                name = os.path.basename(f); p = os.path.join(rd, name)
                if not os.path.exists(p): shutil.copyfile(f, p)
                record(out, 'ckpt/' + name, v, p)
    db.close()

FAM = {
  # development: generated edit schedules on authentic values
  'd-sq-upd': lambda d, rd, o: sqlite_family(d, rd, o, 'imdb', 6000, 6, 11201, {3: 'bulkdelete'}),
  'd-sq-lay': lambda d, rd, o: sqlite_family(d, rd, o, 'agnews', 30000, 6, 11202, {2: 'vacuum', 4: 'pagesize8192'}),
  'd-sst-full': lambda d, rd, o: sst_family(d, rd, o, 'agnews', 30000, 6, 11203, 'snappy'),
  'd-sst-ckpt': lambda d, rd, o: sst_family(d, rd, o, 'agnews', 60000, 6, 11204, 'snappy', mode='ckpt', target=2 << 20, wbuf=4 << 20),
  'd-sst-zfull': lambda d, rd, o: sst_family(d, rd, o, 'agnews', 30000, 6, 11203, 'zstd', restart=8),  # recovery: zstd recipe weight
  'd-sst-zckpt': lambda d, rd, o: sst_family(d, rd, o, 'agnews', 60000, 6, 11204, 'zstd', mode='ckpt', target=2 << 20, wbuf=4 << 20),  # recovery
  'd-sst-lay': lambda d, rd, o: sst_family(d, rd, o, 'agnews', 30000, 6, 11205, 'snappy',
                    layout={2: {'restart': 4}, 3: {'block': 16384}, 4: {'comp': 'none'}, 5: {'comp': 'zstd'}}),
  # held-out (distinct values and writer settings)
  'h-sq-ovf': lambda d, rd, o: sqlite_family(d, rd, o, 'gsm8k', 7000, 6, 11211, {2: 'bulkdelete', 3: 'incremental', 5: 'vacuum'},
                    page_size=1024, without_rowid=True, autovac=2),
  'h-sst-zckpt': lambda d, rd, o: sst_family(d, rd, o, 'dbpedia', 60000, 6, 11212, 'zstd', restart=8, block=8192, mode='ckpt',
                    target=2 << 20, wbuf=4 << 20, index='partitioned'),
  'h-sst-univ': lambda d, rd, o: sst_family(d, rd, o, 'dbpedia', 40000, 6, 11213, 'lz4', restart=16, block=4096, mode='ckpt',
                    target=4 << 20, wbuf=4 << 20, universal=True),
}
if __name__ == '__main__':
    data, fam = sys.argv[1], sys.argv[2]; rd = os.path.join(data, 'raw', fam); os.makedirs(rd, exist_ok=True); out = []
    FAM[fam](data, rd, out)
    with open(os.path.join(data, fam + '.tsv'), 'w') as f:
        for r in out: f.write('\t'.join(map(str, r)) + '\n')
