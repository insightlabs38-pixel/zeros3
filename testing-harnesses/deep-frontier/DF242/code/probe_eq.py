import sys, json, subprocess, glob, shutil
from lib import *
import pyarrow as pa, pyarrow.parquet as pq, pyarrow.compute as pc
s = Srv(9425, "/home/user/lab/st-eq", sys.argv[1])
import s3fs
fs = s3fs.S3FileSystem(key=A, secret=K, client_kwargs={"endpoint_url": s.ep, "region_name": "us-east-1"}); fs.mkdir("wh")
sp = spark(s)
q = lambda x: sp.sql(x).collect()
q("create namespace if not exists z.n")
q("create table z.n.t (id bigint, cat string, v double, note string) using iceberg partitioned by (cat) tblproperties ('format-version'='2','write.parquet.row-group-size-bytes'='65536')")
q("insert into z.n.t select id, cast(id % 3 as string), id*1.5, case when id % 7 = 0 then null else concat('n', id) end from range(0,100000)")
jvm = sp._jvm
tab = jvm.org.apache.iceberg.spark.Spark3Util.loadIcebergTable(sp._jsparkSession, "z.n.t")
def eqfile(name, ids, rows, part, global_=False):
    sch = pa.schema([pa.field(n, t, nullable=True, metadata={b"PARQUET:field_id": str(i).encode()}) for n, t, i in ids])
    t = pa.table({n: [r[k] for r in rows] for k, (n, _, _) in enumerate(ids)}, schema=sch)
    key = tab.location()[len("s3://"):] + f"/data/{part}/eq-{name}.parquet"
    with fs.open(key, "wb") as f: pq.write_table(t, f)
    size = fs.info(key)["size"]
    return key, size, t.num_rows
# equality ids by field: id is 1, note is 4
key, size, n = eqfile("a", [("id", pa.int64(), 1)], [(i,) for i in range(0, 3000, 3)], "cat=0")
ints = sp.sparkContext._gateway.new_array(jvm.int, 1); ints[0] = 1
df = (jvm.org.apache.iceberg.FileMetadata.deleteFileBuilder(tab.spec()).ofEqualityDeletes(ints).withPath("s3://" + key).withFormat("parquet")
      .withFileSizeInBytes(size).withRecordCount(n).withPartitionPath("cat=0").build())
tab.newRowDelta().addDeletes(df).commit()
key, size, n = eqfile("b", [("note", pa.string(), 4)], [("n5",), ("n8",), (None,)], "cat=2")
ints[0] = 4
df = (jvm.org.apache.iceberg.FileMetadata.deleteFileBuilder(tab.spec()).ofEqualityDeletes(ints).withPath("s3://" + key).withFormat("parquet")
      .withFileSizeInBytes(size).withRecordCount(n).withPartitionPath("cat=2").build())
tab.newRowDelta().addDeletes(df).commit()
want = q("select id, v, note from z.n.t where v < 6000")
print("spark rows", len(want), "of", q("select count(*) from z.n.t")[0][0])
T = s.z("table", "list"); T = (T if isinstance(T, list) else [T])[0]["table"]
f = s.z("table", "files", T); print("plan", f["plan"])
print("check", s.z("table", "check", "-deep", T))
r = subprocess.run([s.bin, "view", "open", "-endpoint", s.ep, "-where", "v < 6000", "-columns", "id,v,note", "t=tree:" + T], capture_output=True, text=True)
if r.returncode: print(r.stderr); raise SystemExit
v = json.loads(r.stdout); sel = v["members"][0]["selected"]; print("selected", {k: sel[k] for k in sel if "row" in k})
out = "/home/user/lab/eqcopy"; shutil.rmtree(out, ignore_errors=True)
subprocess.run([s.bin, "view", "copy", "-endpoint", s.ep, "-out", out, v["view"]], capture_output=True, text=True)
got = pa.concat_tables([pq.read_table(x, columns=["id", "v", "note"]) for x in sorted(glob.glob(out + "/**/*.parquet", recursive=True))], promote_options="permissive")
got = got.filter(pc.less(got["v"], 6000))
a = sorted((r.id, r.v, r.note) for r in want); b = sorted(zip(*[got[c].to_pylist() for c in ("id", "v", "note")]), key=lambda x: (x[0], x[1], x[2] or ""))
a = sorted(a, key=lambda x: (x[0], x[1], x[2] or ""))
print("selection rows", len(b), "equal", a == b)
