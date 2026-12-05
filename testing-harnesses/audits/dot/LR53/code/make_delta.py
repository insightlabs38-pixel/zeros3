"""Generate physical DELTA_LENGTH_BYTE_ARRAY Parquet from three public source archives."""
from pathlib import Path
import hashlib,sys,tarfile
import pyarrow as pa, pyarrow.parquet as pq

out=Path(sys.argv[1]);out.mkdir(parents=True,exist_ok=True)
archives=Path(sys.argv[2])
for label,filename in [
    ('go','go1.25.0.tar.gz'),
    ('sqlite','sqlite-3.50.4.tar.gz'),
    ('archive','libarchive-3.8.1.tar.gz'),
]:
    rows=[]
    with tarfile.open(archives/filename,'r|gz') as a:
        for m in a:
            if not m.isfile() or not m.name.endswith(('.c','.go','.h','.md','.json','.txt')) or m.size>650000:
                continue
            for line in a.extractfile(m):
                rows.append(line[:32768])
                if len(rows)==40000:break
            if len(rows)==40000:break
    assert len(rows)>=10000,(filename,len(rows))
    # Each output row is its original byte sequence. Do not sort or shuffle:
    # changes in consecutive line length are the thing being priced.
    t=pa.table({'line':pa.array(rows,type=pa.binary())})
    for codec,group in [('none',8192),('snappy',12000)]:
        target=out/f'{label}-delta-{codec}.parquet'
        pq.write_table(t,target,compression=codec,row_group_size=group,data_page_size=65536,
            use_dictionary=False,column_encoding={'line':'DELTA_LENGTH_BYTE_ARRAY'},
            write_batch_size=256,data_page_version='2.0',write_page_index=True)
        r=pq.ParquetFile(target)
        assert r.metadata.num_rows==len(rows)
        assert 'DELTA_LENGTH_BYTE_ARRAY' in r.metadata.row_group(0).column(0).encodings
        print(target.name,len(rows),target.stat().st_size,hashlib.file_digest(target.open('rb'),'sha256').hexdigest())
