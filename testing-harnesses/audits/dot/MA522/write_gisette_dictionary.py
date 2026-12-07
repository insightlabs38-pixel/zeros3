#!/usr/bin/env python3
"""UCI Gisette validation matrix, values and order unchanged, no labels."""
import io
from pathlib import Path
import sys
import zipfile
import numpy as np
import pyarrow as pa
import pyarrow.parquet as pq

p,o=map(Path,sys.argv[1:])
o.mkdir(parents=True,exist_ok=True)
with zipfile.ZipFile(p) as z:
    member=z.getinfo("GISETTE/gisette_valid.data")
    assert 10_000_000 <= member.file_size <= 13_000_000
    with z.open(member) as f:
        mat=np.loadtxt(io.TextIOWrapper(f,encoding="ascii"),dtype=np.int32)
assert mat.shape==(1000,5000)
for col in (256,1024):
    schema=pa.schema([pa.field(f"f{i:04d}",pa.int32(),nullable=False) for i in range(col)])
    tbl=pa.Table.from_arrays([pa.array(np.ascontiguousarray(mat[:,i]),type=pa.int32()) for i in range(col)],schema=schema)
    variants=[("NONE","2.0"),("SNAPPY","2.0")]
    if col==256: variants.append(("SNAPPY","1.0"))
    for codec,v in variants:
        f=o/f"gisette-dict-{col}-{codec.lower()}-v{v[0]}.parquet"
        pq.write_table(tbl,f,row_group_size=256,compression=codec,write_statistics=True,use_dictionary=True,
                       data_page_version=v,write_page_checksum=False)
        got=pq.read_table(f,use_threads=False)
        assert got.equals(tbl)
        meta=pq.ParquetFile(f).metadata
        assert (meta.num_rows,meta.num_columns,meta.num_row_groups)==(1000,col,4)
        print(f.name,pa.__version__,meta.num_rows,meta.num_columns,meta.num_row_groups,f.stat().st_size)
