#!/usr/bin/env python3
"""Produce a no-dictionary metadata catalog using two genuine writers."""
import hashlib
from pathlib import Path
import sys
import tarfile

import duckdb
import pyarrow as pa
import pyarrow.parquet as pq

go,arc,out=map(Path,sys.argv[1:])
g=go/"src"
assert (go/"VERSION").read_text().splitlines()[0]=="go1.27.0"
with tarfile.open(arc,"r:gz") as f:
    public_paths=sorted({x.name for x in f if x.isreg()})
stdlib_paths=sorted(p.relative_to(g).as_posix() for p in g.rglob("*") if not p.is_symlink() and p.is_file())
out.mkdir(parents=True,exist_ok=True)
for label,paths in (("curl-paths",public_paths),("go-src-paths",stdlib_paths)):
    assert len(paths)>4000 and len(set(paths))==len(paths)
    h=hashlib.sha256()
    for path in paths:
        r=path.encode("utf-8")
        h.update(len(r).to_bytes(4,"little"));h.update(r)
    print(label,len(paths),h.hexdigest(),duckdb.__version__,pa.__version__,sep="\t")
    t=pa.Table.from_arrays([pa.array(paths,type=pa.string())],schema=pa.schema([pa.field("path",pa.string(),nullable=False)]))
    con=duckdb.connect(config={"threads":1,"preserve_insertion_order":True})
    con.register("path_catalog",t)
    name=out/f"{label}-duckdb.parquet"
    q=str(name).replace("'","''")
    con.execute(f"COPY (SELECT path FROM path_catalog) TO '{q}' (FORMAT PARQUET, COMPRESSION UNCOMPRESSED, ROW_GROUP_SIZE 2048, DICTIONARY_SIZE_LIMIT 0)")
    c=pq.read_table(name,use_threads=False)
    assert c.column("path").to_pylist()==paths
    name=out/f"{label}-arrow.parquet"
    pq.write_table(t,name,row_group_size=2048,data_page_version="2.0",compression="NONE",use_dictionary=False,write_page_checksum=False)
    assert pq.read_table(name,use_threads=False).equals(t)
    for file in out.glob(f"{label}-*.parquet"):
        md=pq.ParquetFile(file).metadata
        assert md.num_rows==len(paths)
        for j in range(md.num_row_groups):
            cc=md.row_group(j).column(0)
            assert cc.physical_type=="BYTE_ARRAY" and cc.compression=="UNCOMPRESSED" and "RLE_DICTIONARY" not in cc.encodings
        print(file.name,file.stat().st_size,hashlib.sha256(file.read_bytes()).hexdigest(),sep="\t")
