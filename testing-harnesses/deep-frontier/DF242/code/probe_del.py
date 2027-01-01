import sys
from lib import *
s = Srv(9422, "/home/user/lab/st-del", sys.argv[1])
import s3fs
fs = s3fs.S3FileSystem(key=A, secret=K, client_kwargs={"endpoint_url": s.ep, "region_name": "us-east-1"}); fs.mkdir("wh")
sp = spark(s)
def run(q):
    try: r = sp.sql(q).collect(); print("OK ", q[:90], r[:4]); return r
    except Exception as e: print("ERR", q[:90], "->", " | ".join(l for l in str(e).splitlines() if "Exception" in l or "rror" in l)[:900])
run("create namespace if not exists z.n")
run("create table z.n.t (id bigint, cat string, v double) using iceberg partitioned by (cat) tblproperties ('format-version'='2','write.delete.mode'='merge-on-read','write.update.mode'='merge-on-read','write.merge.mode'='merge-on-read')")
run("insert into z.n.t select id, cast(id % 3 as string), id*1.5 from range(0,1000)")
run("delete from z.n.t where id % 10 = 0")
run("select count(*) from z.n.t")
run("update z.n.t set v = -1 where id < 50")
run("select count(*), sum(v) from z.n.t")
run("select content, count(*), sum(record_count) from z.n.t.all_delete_files group by content")
T = s.z("table", "list"); T = (T if isinstance(T, list) else [T])[0]["table"]
f = s.z("table", "files", T); print("plan", f["plan"]); print("first", {k: f["files"][0][k] for k in ("path","records","deletes") if k in f["files"][0]})
print("check", s.z("table", "check", "-deep", T))
c = s.cat(); t = c.load_table("n.t"); a = t.scan().to_arrow(); print("pyiceberg rows", len(a), "sum v", sum(x for x in a["v"].to_pylist()))
