import pyarrow as pa, pyarrow.parquet as pq
from pathlib import Path
from decimal import Decimal
import sys
out=Path(sys.argv[1]);out.mkdir(parents=True,exist_ok=True)
cases=[("café","12.34",-0.0),("café","12.34",0.0),("café","-12.34",0.0),("林","12.34",0.0),(None,"0.00",float("nan")),(None,None,None),(None,"0.00",float("nan"))]
schema=pa.schema([pa.field("id",pa.int32(),nullable=False,metadata={b"PARQUET:field_id":b"1"}),pa.field("s",pa.string(),metadata={b"PARQUET:field_id":b"2"}),pa.field("d",pa.decimal128(9,2),metadata={b"PARQUET:field_id":b"3"}),pa.field("f",pa.float64(),metadata={b"PARQUET:field_id":b"4"})])
for j,(s,d,f) in enumerate(cases):
 t=pa.Table.from_pylist([dict(id=j+1,s=s,d=Decimal(d) if d is not None else None,f=f)],schema=schema)
 pq.write_table(t,out/f"data{j}.parquet",compression=None)
 if j in (0,2,4,5):
  pq.write_table(t.select(["id"]),out/f"eq{j}.parquet",compression=None)
