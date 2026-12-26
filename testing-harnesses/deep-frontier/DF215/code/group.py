"""One collection through the group's commands, read by DuckDB and pyiceberg at each place. group.py ZEROS3 WORK GREEN.parquet GREEN.parquet NEWER.parquet"""
import shutil, sys, pyarrow.compute as pc
from tables import *
from pyiceberg.table import StaticTable

Z, W, *months = sys.argv[1:]
shutil.rmtree(W, ignore_errors=True)
os.makedirs(W)
a, b = Server(Z, W + "/a", 9401), Server(Z, W + "/b", 9402)
for s in (a, b):
    for n in ("lake", "tables", "eu"):
        s.s3().create_bucket(Bucket=n)
con = {a: duck(a), b: duck(b)}


def look(s, md, what, col="trip_distance"):
    q = f"select count(*), round(sum(total_amount), 2), count(*) filter ({col} > 10) from iceberg_scan('{md}')"
    x = con[s].sql(q).fetchone()
    t = StaticTable.from_metadata(md, {"s3.endpoint": s.url, "s3.path-style-access": "true", "py-io-impl": "pyiceberg.io.pyarrow.PyArrowFileIO", "s3.region": "us-east-1"}).scan().to_arrow()
    y = (len(t), round(pc.sum(t["total_amount"]).as_py(), 2), pc.sum(pc.greater(t[col], 10)).as_py())
    print(what, x)
    assert x[:1] == y[:1] and x[2] == y[2] and abs(x[1] - y[1]) < 0.05, (x, y)
    return x


def put(i):
    t = pq.read_table(months[i])
    t = t.drop_columns([c for c in t.column_names if pa.types.is_null(t.schema.field(c).type)])
    pq.write_table(t, W + "/m.parquet")
    a.s3().upload_file(W + "/m.parquet", "lake", f"trips/month={i + 1}/m.parquet")


put(0)
put(1)
c = z3(Z, "capture", "create", "-endpoint", a.url, "-name", "trips", "data=s3://lake/trips")["series"]
p = z3(Z, "dataset", "publish", "-endpoint", a.url, c, "s3://tables/trips")
one = look(a, p["metadata"], "published (DF214)")
z3(Z, "iceberg", "export", "-endpoint", a.url, "-out", W + "/1.tar", p["metadata"])
put(2)  # another schema: a column more
z3(Z, "capture", "take", "-endpoint", a.url, c)
p = z3(Z, "dataset", "publish", "-endpoint", a.url, c, "s3://tables/trips")
two = look(a, p["metadata"], "with a month and a column more")
e = z3(Z, "iceberg", "export", "-endpoint", a.url, "-base", W + "/1.tar", "-out", W + "/2.tar", p["metadata"])
r = z3(Z, "iceberg", "import", "-endpoint", b.url, "-to", "s3://eu/trips", W + "/1.tar", W + "/2.tar")[-1]
assert look(b, r["metadata_location"], "elsewhere (DF215)") == two
t = z3(Z, "table", "import", "-endpoint", b.url, r["metadata_location"])
assert look(b, t["metadata"], "a native table (DF212)") == two
t = z3(Z, "table", "evolve", "-endpoint", b.url, t["table"], "rename:trip_distance:miles")
assert look(b, t["metadata"], "with a new name", "miles") == two
k = z3(Z, "iceberg", "clone", "-endpoint", b.url, "-ref", "capture-1", t["metadata"], "s3://eu/first")
assert look(b, k["metadata_location"], "its first version, by itself", "miles") == one
v = z3(Z, "view", "open", "-endpoint", b.url, "-columns", "total_amount,PULocationID", "-where", "PULocationID = 74", "t=tree:" + t["table"])
view = v["view"]
got = con[b].sql(f"select count(*), round(sum(total_amount), 2) from read_parquet('s3://view-{view}/t/**/*.parquet', union_by_name=true) where PULocationID = 74").fetchone()
want = con[b].sql(f"select count(*), round(sum(total_amount), 2) from iceberg_scan('{t['metadata']}') where PULocationID = 74").fetchone()
print("a selection of the table (DF213)", got)
assert got == want
for s, m in ((a, p["metadata"]), (b, r["metadata_location"]), (b, t["metadata"]), (b, k["metadata_location"])):
    assert not z3(Z, "iceberg", "verify", "-endpoint", s.url, "-deep", m)["problems"]
print("all verified; the increment had", e["bytes_in_export"], "of", e["bytes"], "bytes")
