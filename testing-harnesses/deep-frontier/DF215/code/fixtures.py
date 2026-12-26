"""Makes testdata/df215: exports of small tables that pyiceberg and Spark wrote. fixtures.py ZEROS3 GREEN-2024-11.parquet GREEN-2025-01.parquet OUT"""
import os, shutil, sys, tempfile
from tables import *
from spark_session import spark, metadata
from pyiceberg.expressions import LessThan
from pyiceberg.transforms import DayTransform

Z, first, second, out = sys.argv[1:]
W = tempfile.mkdtemp()
shutil.rmtree(out, ignore_errors=True)
os.makedirs(out)
a = Server(Z, W + "/a", 9121)
s3 = a.s3()
s3.create_bucket(Bucket="lake")
s3.create_bucket(Bucket="inbox")


def export(name, table, *more):
    print(z3(Z, "iceberg", "export", "-endpoint", a.url, "-compression", "lzma", "-out", f"{out}/{name}.tar", *more, table))


cat = catalog("a", a, W)
cat.create_namespace("ns")
one = pq.read_table(first).slice(0, 240)
two = pq.read_table(second).slice(0, 160)
t = cat.create_table("ns.green", one.schema, properties={"write.data.path": "s3://lake/wh/ns/green/data", "write.metadata.path": "s3://lake/wh/ns/green/metadata"})
with t.update_spec() as u:
    u.add_identity("payment_type")
t.append(one)
t.manage_snapshots().create_tag(t.current_snapshot().snapshot_id, "nov").commit()
export("green1", t.metadata_location)
with t.update_schema() as u:  # a column that the data got in 2025, and a new name
    u.union_by_name(two.schema)
with t.update_schema() as u:
    u.rename_column("ehail_fee", "hail_fee")
t.append(two.rename_columns(["hail_fee" if c == "ehail_fee" else c for c in two.column_names]))
t.delete(LessThan("trip_distance", 0.8))
export("green2", t.metadata_location, "-base", f"{out}/green1.tar")

pq.write_table(one.slice(0, 50), W + "/x.parquet")
s3.upload_file(W + "/x.parquet", "inbox", "2024/drop=1/x.parquet")
t = cat.create_table("ns.outside", one.schema)
t.append(one.slice(50, 20))
t.add_files(["s3://inbox/2024/drop=1/x.parquet"])
export("outside", t.metadata_location)

sp = spark(W, a.url)
sp.sql("create namespace j.ns")
sp.read.parquet(first).drop("ehail_fee").limit(300).createOrReplaceTempView("src")
for v in (2, 3):
    n = f"j.ns.v{v}"
    sp.sql(f"create table {n} using iceberg partitioned by (payment_type) tblproperties('format-version'='{v}','write.delete.mode'='merge-on-read',"
           "'write.update.mode'='merge-on-read','write.delete.granularity'='partition') as select * from src")
    sp.sql(f"insert into {n} select * from src limit 40")
    sp.sql(f"delete from {n} where trip_distance<1.0")
    sp.sql(f"update {n} set fare_amount=0 where fare_amount>50")
    if v == 3:
        sp.sql("call j.system.compute_table_stats('ns.v3')").collect()
    export(f"v{v}", metadata(sp, n))
