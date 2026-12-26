from lib import *
import pyarrow as pa, pyarrow.parquet as pq
s=Srv(9325,"duckcat"); s.fs.mkdir("wh"); s.fs.mkdir("raw"); s.fs.put("data/green_2024-01.parquet","raw/a.parquet")
r=s.z("table","create","-name","n.t","-allow-unmapped","s3://raw/a.parquet")
q=s.duck()
for opt in ("AUTHORIZATION_TYPE 'sigv4', SIGV4_SERVICE 's3', SIGV4_REGION 'us-east-1'","AUTHORIZATION_TYPE 'sigv4', SIGNING_NAME 's3', SIGNING_REGION 'us-east-1'","AUTHORIZATION_TYPE 'sigv4'"):
    try: q.execute(f"ATTACH 'wh' AS z (TYPE iceberg, ENDPOINT '{s.ep}/_zeros3/v1/iceberg', {opt})"); print("ok",opt); break
    except Exception as e: print(opt[:60],"->",str(e)[:330].replace("\n"," "))
else: raise SystemExit
def run(x):
    try: r=q.execute(x).fetchall(); print(x[:70],r[:3]); return r
    except Exception as e: print(x[:70],"->",str(e)[:300].replace("\n"," "))
run("select count(*) from z.n.t"); run("insert into z.n.t select * from z.n.t limit 1000"); run("select count(*) from z.n.t"); run("create table z.n.u(a int, b varchar)"); run("insert into z.n.u values (1,'x'),(2,null)"); run("select * from z.n.u"); run("create table z.n.v as select 1 as a"); run("delete from z.n.u where a=1"); run("update z.n.u set b='q' where a=2"); run("select * from z.n.u"); run("alter table z.n.u add column c int")
for t in s.z("table","list") if isinstance(s.z("table","list"),list) else [s.z("table","list")]: c=s.z("table","check","-deep",t["table"]); print(t["name"],t["records"],c.get("problems"),c.get("unused"))
