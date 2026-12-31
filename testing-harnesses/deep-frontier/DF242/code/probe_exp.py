import sys
from lib import *
s = Srv(9427, "/home/user/lab/st-exp", sys.argv[1])
import s3fs
fs = s3fs.S3FileSystem(key=A, secret=K, client_kwargs={"endpoint_url": s.ep, "region_name": "us-east-1"}); fs.mkdir("wh")
sp = spark(s)
def run(q):
    try: r = sp.sql(q).collect(); print("OK ", q[:100], r[:3]); return r
    except Exception as e: print("ERR", q[:100], "->", " | ".join(l for l in str(e).splitlines() if "Exception" in l or "rror" in l)[:300])
run("create namespace if not exists z.n")
run("create table z.n.t (id bigint) using iceberg tblproperties ('format-version'='2')")
for i in range(4): run(f"insert into z.n.t select id from range({i*10},{i*10+10})")
T = s.z("table", "list"); T = (T if isinstance(T, list) else [T])[0]["table"]
print("before", len(s.z("table", "show", T)["snapshots"]))
run("call z.system.expire_snapshots(table => 'n.t', older_than => TIMESTAMP '2100-01-01 00:00:00', retain_last => 1)")
print("after", len(s.z("table", "show", T)["snapshots"]))
run("select count(*) from z.n.t")
print("check", s.z("table", "check", "-deep", T))
run("insert into z.n.t select id from range(100,110)")
print("check after next", s.z("table", "check", "-deep", T), s.z("table", "show", T).get("properties", {}).get("zeros3.expired-metadata"))
