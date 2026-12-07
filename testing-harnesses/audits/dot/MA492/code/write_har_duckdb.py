#!/usr/bin/env python3
"""Preserve public UCI HAR test feature order; exclude labels and subject IDs."""
import io, os, sys, zipfile
from pathlib import Path
import duckdb

def main(archive, out):
    out.mkdir(parents=True,exist_ok=True)
    path=out/'test_features.csv'
    with zipfile.ZipFile(archive) as a:
        meta=a.getinfo("UCI HAR Dataset.zip")
        assert meta.file_size < 70_000_000
        with zipfile.ZipFile(io.BytesIO(a.read(meta))) as z, path.open("w") as f:
            member=z.getinfo("UCI HAR Dataset/test/X_test.txt")
            assert member.file_size < 40_000_000
            n=0
            for line in z.open(member):
                fields=line.decode("ascii").split()
                assert len(fields)==561
                f.write(','.join(fields)+'\n')
                n+=1
            assert n==2947
    con=duckdb.connect(config={"threads":1,"preserve_insertion_order":True})
    names=[f'v{i:03d}' for i in range(561)]
    cols="{"+",".join(f"'{c}': 'FLOAT'" for c in names)+"}"
    con.execute(f"CREATE TABLE features AS SELECT * FROM read_csv(?, columns={cols}, header=false, delim=',')",[str(path)])
    assert con.execute("SELECT count(*) FROM features").fetchone()==(2947,)
    for width in (16,128,561):
        for mode in ("uncompressed","zstd"):
            name=str(out/f"har-{width}-{mode}.parquet").replace("'","''")
            selection=','.join(names[:width])
            con.execute(f"""COPY (SELECT {selection} FROM features) TO '{name}'
                         (FORMAT PARQUET, COMPRESSION {mode}, ROW_GROUP_SIZE 2048,
                          DICTIONARY_SIZE_LIMIT 0)""")
            rows=con.execute("SELECT count(*) FROM read_parquet(?)",[str(out/f"har-{width}-{mode}.parquet")]).fetchone()
            assert rows==(2947,)
            val=con.execute("SELECT row_group_id, count(*),sum(num_values) FROM parquet_metadata(?) GROUP BY row_group_id ORDER BY row_group_id",[str(out/f"har-{width}-{mode}.parquet")]).fetchall()
            assert sum(v[2] for v in val)==2947*width
            print(width,mode,duckdb.__version__,val)
    path.unlink()

if __name__ == "__main__":
    main(*map(Path,sys.argv[1:]))
