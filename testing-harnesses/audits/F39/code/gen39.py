#!/usr/bin/env python3
"""F39 hard-codec Parquet history generator (lab only; venv: pyarrow 26.0.1, polars 2.2.0).
Authentic values from public Hugging Face parquet (F38's sources); GENERATED edit schedules (labelled as such):
each version updates ~0.5% of rows, deletes ~0.2%, inserts ~1% (F38 evolve()). Writers: pyarrow (Arrow C++,
google/brotli and lz4 libraries) or polars (Rust writers). Usage: gen39.py DATA FAMILY.
Writes DATA/raw/FAMILY/vN.parquet and DATA/FAMILY.tsv (key, vi, vN, sha256, size, path)."""
import hashlib, os, random, sys, urllib.request

SRC = {'imdb': 'https://huggingface.co/api/datasets/stanfordnlp/imdb/parquet/plain_text/train/0.parquet',
       'agnews': 'https://huggingface.co/api/datasets/fancyzhx/ag_news/parquet/default/train/0.parquet',
       'squad': 'https://huggingface.co/api/datasets/rajpurkar/squad/parquet/plain_text/train/0.parquet',
       'gsm8k': 'https://huggingface.co/api/datasets/openai/gsm8k/parquet/main/train/0.parquet'}

# family: (dataset, rows, versions, seed, writer, codec, row group rows)
FAM = {
    'd-pq-br': ('agnews', 40000, 4, 391, 'pyarrow', 'brotli', 8192),
    'd-pq-lz4': ('agnews', 40000, 4, 392, 'pyarrow', 'lz4_raw', 8192),
    'h-pq-br': ('squad', 40000, 4, 393, 'pyarrow', 'brotli', 8192),  # held-out (FROZEN.md)
}


def src(data, name):
    import pyarrow.parquet as pq
    p = os.path.join(data, 'raw', 'src-' + name + '.parquet')
    os.makedirs(os.path.dirname(p), exist_ok=True)
    if not os.path.exists(p):
        urllib.request.urlretrieve(SRC[name], p + '.part')
        os.rename(p + '.part', p)
    return pq.read_table(p)


def main():
    data, fam = sys.argv[1], sys.argv[2]
    ds, nrows, nver, seed, writer, codec, rgs = FAM[fam]
    import pyarrow as pa, pyarrow.parquet as pq
    t = src(data, ds)
    cols = t.column_names
    rows = [list(r) for r in zip(*[t.column(c).to_pylist() for c in cols])]
    pool = rows[nrows:]
    rows = rows[:nrows]
    rng = random.Random(seed)
    ti = max((i for i in range(len(cols)) if isinstance(rows[0][i], str)), key=lambda i: len(rows[0][i] or ''))
    rd = os.path.join(data, 'raw', fam)
    os.makedirs(rd, exist_ok=True)
    out = []
    for v in range(nver):
        if v:
            for _ in range(max(1, len(rows) // 200)):
                i = rng.randrange(len(rows))
                rows[i][ti] = rows[i][ti] + f' [edit v{v}]'
            for _ in range(max(1, len(rows) // 500)):
                del rows[rng.randrange(len(rows))]
            for _ in range(max(1, len(rows) // 100)):
                rows.insert(rng.randrange(len(rows) + 1), pool[rng.randrange(len(pool))][:])
        tab = pa.table({c: [r[i] for r in rows] for i, c in enumerate(cols)})
        p = os.path.join(rd, f'v{v}.parquet')
        if writer == 'pyarrow':
            pq.write_table(tab, p, compression=codec, row_group_size=rgs)
        else:
            import polars as pl
            pl.from_arrow(tab).write_parquet(p, compression=codec, row_group_size=rgs)
        b = open(p, 'rb').read()
        out.append(('data.parquet', v, f'v{v}', hashlib.sha256(b).hexdigest(), len(b), os.path.abspath(p)))
        print(fam, v, len(b), flush=True)
    with open(os.path.join(data, fam + '.tsv'), 'w') as f:
        for r in out:
            f.write('\t'.join(map(str, r)) + '\n')


if __name__ == '__main__':
    main()
