import sys
from lib import *
s = Srv(9426, "/home/user/lab/st-maint", sys.argv[1])
import s3fs
fs = s3fs.S3FileSystem(key=A, secret=K, client_kwargs={"endpoint_url": s.ep, "region_name": "us-east-1"}); fs.mkdir("wh")
sp = spark(s)
def run(q):
    try: r = sp.sql(q).collect(); print("OK ", q[:100], r[:3]); return r
    except Exception as e: print("ERR", q[:100], "->", " | ".join(l for l in str(e).splitlines() if "Exception" in l or "rror" in l)[:700])
run("create namespace if not exists z.n")
run("create table z.n.t (id bigint, cat string, v double) using iceberg partitioned by (cat) tblproperties ('format-version'='2','write.delete.mode'='merge-on-read','write.update.mode'='merge-on-read','write.merge.mode'='merge-on-read')")
run("insert into z.n.t select id, cast(id % 3 as string), id*1.5 from range(0,30000)")
run("insert into z.n.t select id, cast(id % 3 as string), id*1.5 from range(30000,60000)")
run("delete from z.n.t where id % 10 = 0")
run("update z.n.t set v = -1 where id < 500")
run("merge into z.n.t t using (select id, 'x' as cat, 7.0 as v from range(100, 200)) s on t.id = s.id when matched then update set v = s.v when not matched then insert *")
a = run("select count(*), sum(v), sum(id) from z.n.t")
run("select count(*) from z.n.t.delete_files")
run("call z.system.rewrite_position_delete_files(table => 'n.t', options => map('rewrite-all','true'))")
run("call z.system.rewrite_data_files(table => 'n.t', options => map('min-input-files','1','delete-file-threshold','1'))")
b = run("select count(*), sum(v), sum(id) from z.n.t")
print("same after compaction", a == b)
run("call z.system.expire_snapshots(table => 'n.t', older_than => TIMESTAMP '2100-01-01 00:00:00', retain_last => 1)")
c = run("select count(*), sum(v), sum(id) from z.n.t"); print("same after expiry", a == c)
run("select count(*) from z.n.t.delete_files")
T = s.z("table", "list"); T = (T if isinstance(T, list) else [T])[0]["table"]
print("check", s.z("table", "check", "-deep", T))
print("show", {k: v for k, v in s.z("table", "show", T).items() if k in ("records", "files", "delete_files", "deletes")})
