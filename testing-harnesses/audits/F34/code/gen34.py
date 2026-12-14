#!/usr/bin/env python3
"""F34 copy of the F32 columnar/database history generator from authentic Hugging Face parquet rows (semi-synthetic histories:
authentic values, generated edit schedule). Usage: gen32.py DATA family. Writes DATA/raw/<family>/ and DATA/<family>.tsv.
Each version: ~0.5% of rows updated in place (text field suffix edit), ~1% appended, ~0.2% deleted (seeded)."""
import hashlib, os, random, sqlite3, sys, urllib.request
import pyarrow as pa, pyarrow.parquet as pq
SRC = {'imdb': 'https://huggingface.co/api/datasets/stanfordnlp/imdb/parquet/plain_text/train/0.parquet',
       'agnews': 'https://huggingface.co/api/datasets/fancyzhx/ag_news/parquet/default/train/0.parquet',
       'squad': 'https://huggingface.co/api/datasets/rajpurkar/squad/parquet/plain_text/train/0.parquet',
       'gsm8k': 'https://huggingface.co/api/datasets/openai/gsm8k/parquet/main/train/0.parquet'}
FAM = {'d-parquet': ('parquet', 'imdb', 'snappy', 3201, 4),
       'd-sqlite':  ('sqlite', 'agnews', None, 3202, 4),
       'c-parquet': ('parquet', 'squad', 'zstd', 3301, 4),
       'c-sqlite':  ('sqlite', 'gsm8k', None, 3302, 4),
       # F34 held-out controls (new seeds/codec; sources shared with F32, so controls only)
       'h-parquet': ('parquet', 'squad', 'gzip', 3401, 4),
       'h-sqlite':  ('sqlite', 'gsm8k', None, 3402, 4)}
def src(data, name):
    p = os.path.join(data, 'raw', 'src-' + name + '.parquet')
    if not os.path.exists(p):
        urllib.request.urlretrieve(SRC[name], p + '.part'); os.rename(p + '.part', p)
    return pq.read_table(p)
def rows_of(t):
    cols = t.column_names
    return cols, [list(r) for r in zip(*[t.column(c).to_pylist() for c in cols])]
def textcol(cols, rows):
    return max((i for i in range(len(cols)) if isinstance(rows[0][i], str)), key=lambda i: len(rows[0][i]))
def evolve(rng, rows, ti, n_total, version):
    out = [r[:] for r in rows]
    for _ in range(max(1, len(out) // 200)):
        i = rng.randrange(len(out)); out[i][ti] = out[i][ti] + f' [edit v{version}]'
    for _ in range(max(1, len(out) // 500)):
        del out[rng.randrange(len(out))]
    for _ in range(max(1, len(out) // 100)):
        out.append(rows[rng.randrange(len(rows))][:])
    return out
def main():
    data, fam = sys.argv[1], sys.argv[2]
    kind, name, codec, seed, nver = FAM[fam]
    rng = random.Random(seed)
    t = src(data, name)
    cols, rows = rows_of(t)
    if kind == 'sqlite': rows = rows[:len(rows) // 4]
    ti = textcol(cols, rows)
    rd = os.path.join(data, 'raw', fam); os.makedirs(rd, exist_ok=True)
    out = []
    for v in range(nver):
        if v: rows = evolve(rng, rows, ti, len(rows), v)
        p = os.path.join(rd, f'v{v}.{kind}')
        if kind == 'parquet':
            tab = pa.table({c: [r[i] for r in rows] for i, c in enumerate(cols)})
            pq.write_table(tab, p, compression=codec, row_group_size=4096)
            key = 'data.parquet'
        else:
            if v == 0:
                livep = os.path.join(rd, 'live.sqlite'); db = sqlite3.connect(livep); db.execute('pragma page_size=4096')
                db.execute('create table t(id integer primary key, ' + ', '.join(f'c{i}' for i in range(len(cols))) + ')')
                db.executemany('insert into t(' + ', '.join(f'c{i}' for i in range(len(cols))) + ') values (' + ','.join('?' * len(cols)) + ')', rows)
                db.execute(f'create index ix on t(c{ti})'); db.commit(); live = db
            else:
                n = live.execute('select max(id) from t').fetchone()[0]
                for _ in range(n // 200):
                    live.execute(f'update t set c{ti} = c{ti} || ? where id = ?', (f' [edit v{v}]', rng.randrange(1, n)))
                for _ in range(n // 500):
                    live.execute('delete from t where id = ?', (rng.randrange(1, n),))
                for _ in range(n // 100):
                    r = rows[rng.randrange(len(rows))]
                    live.execute('insert into t(' + ', '.join(f'c{i}' for i in range(len(cols))) + ') values (' + ','.join('?' * len(cols)) + ')', r)
                live.commit()
            live.execute('pragma wal_checkpoint'); b = open(livep, 'rb').read(); open(p, 'wb').write(b)
            key = 'data.sqlite'
        b = open(p, 'rb').read()
        out.append((key, v, f'v{v}', hashlib.sha256(b).hexdigest(), len(b), os.path.abspath(p)))
        print(fam, v, len(b), flush=True)
    with open(os.path.join(data, fam + '.tsv'), 'w') as f:
        for r in out: f.write('\t'.join(map(str, r)) + '\n')
main()
