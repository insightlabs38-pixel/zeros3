"""lab.py BIN ROUNDS: OWID COVID-19 data (429k rows, 67 columns) as an Iceberg table that Spark 3.5 / Iceberg 1.10 writes through the
store's catalog; three real kinds of change (a retraction, a correction, a revised week as MERGE), each in copy-on-write (C, the pin's
only way) and merge-on-read (M, new), in fresh tables on one server, interleaved. Then reads: Spark, pyiceberg, a selection."""
import sys, json, subprocess, time, os, shutil, glob
from lib import *
import pyarrow as pa, pyarrow.parquet as pq, pyarrow.compute as pc
BIN, ROUNDS = sys.argv[1], int(sys.argv[2])
CSV = "/home/user/data/owid-covid-data.csv"
store = "/home/user/lab2/st"
s = Srv(9431, store, BIN)
import s3fs
fs = s3fs.S3FileSystem(key=A, secret=K, client_kwargs={"endpoint_url": s.ep, "region_name": "us-east-1"}); fs.mkdir("wh")
sp = spark(s, cores=4)
q = lambda x: sp.sql(x).collect()
src = sp.read.option("header", True).option("inferSchema", True).csv(CSV).cache(); src.count(); src.createOrReplaceTempView("owid")
q("create namespace if not exists z.n")
du = lambda: int(subprocess.run(["du", "-sb", store], capture_output=True, text=True).stdout.split()[0])
STEPS = [("retract", "delete from z.n.{t} where iso_code like 'OWID_%'"),
         ("correct", "update z.n.{t} set new_deaths = coalesce(new_deaths, 0) + 1, total_deaths = coalesce(total_deaths, 0) + 1 where iso_code = 'USA' and date between '2021-01-01' and '2021-03-31'"),
         ("revise", "merge into z.n.{t} t using (select location, date, max(new_cases) * 1.01 as nc from owid where date between '2022-06-01' and '2022-06-07' and iso_code not like 'OWID_%' group by location, date) r on t.location = r.location and t.date = r.date when matched then update set new_cases = r.nc")]
out = open("/home/user/lab2/lab.jsonl", "a")
def summary(t):
    return q(f"select summary from z.n.{t}.snapshots order by committed_at desc limit 1")[0][0]
for rnd in range(ROUNDS):
    for mode in (["C", "M"] if rnd % 2 == 0 else ["M", "C"]):
        t = f"{mode.lower()}{rnd}"
        how = "copy-on-write" if mode == "C" else "merge-on-read"
        q(f"create table z.n.{t} using iceberg partitioned by (years(date)) tblproperties ('format-version'='2','write.delete.mode'='{how}','write.update.mode'='{how}','write.merge.mode'='{how}','write.parquet.row-group-size-bytes'='4194304') as select * from owid")
        for name, sql in STEPS:
            b0, t0 = du(), time.time()
            q(sql.format(t=t))
            wall = time.time() - t0
            sm = summary(t)
            rec = {"round": rnd, "mode": mode, "step": name, "wall_s": round(wall, 3), "store_growth": du() - b0,
                   "added_files_size": int(sm.get("added-files-size", 0)), "added_data_files": int(sm.get("added-data-files", 0)),
                   "added_delete_files": int(sm.get("added-delete-files", 0)), "removed_data_files": int(sm.get("deleted-data-files", 0))}
            out.write(json.dumps(rec) + "\n"); out.flush(); print(rec)
        t0 = time.time(); r = q(f"select count(*), sum(xxhash64(iso_code, date, new_cases, new_deaths, total_deaths)) from z.n.{t}")[0]; rd = time.time() - t0
        L = s.z("table", "list"); L = L if isinstance(L, list) else [L]
        T = [x for x in L if x.get("name") == f"n.{t}"][0]
        t0 = time.time(); a = s.cat().load_table(f"n.{t}").scan(selected_fields=("iso_code", "date", "new_cases")).to_arrow(); pyi = time.time() - t0
        W = "location = 'Germany' AND new_cases > 1000"
        want = sorted((str(x[0]), x[1]) for x in q(f"select date, new_cases from z.n.{t} where location = 'Germany' and new_cases > 1000"))
        t0 = time.time()
        v = json.loads(subprocess.run([BIN, "view", "open", "-endpoint", s.ep, "-where", W, "-columns", "date,new_cases", "t=tree:" + T["table"]], capture_output=True, text=True, check=True).stdout)
        vo = time.time() - t0
        cp = "/home/user/lab2/copy"; shutil.rmtree(cp, ignore_errors=True)
        subprocess.run([BIN, "view", "copy", "-endpoint", s.ep, "-out", cp, v["view"]], capture_output=True, check=True)
        g = pa.concat_tables([pq.read_table(x) for x in glob.glob(cp + "/**/*.parquet", recursive=True)], promote_options="permissive")
        g = g.filter(pc.and_(pc.equal(g["location"], "Germany"), pc.greater(g["new_cases"], 1000)))
        got = sorted((str(d), n) for d, n in zip(g["date"].to_pylist(), g["new_cases"].to_pylist()))
        sel = v["members"][0]["selected"]
        rec = {"round": rnd, "mode": mode, "step": "read", "rows": r[0], "digest": r[1], "spark_scan_s": round(rd, 3), "pyiceberg_rows": a.num_rows, "pyiceberg_s": round(pyi, 3),
               "selection_open_s": round(vo, 3), "selection_rows_equal_spark": got == want, "selection_rows": len(got), "spark_rows": len(want), "selection_bytes": sel["bytes"], "source_bytes": sel["source_bytes"],
               "row_groups_rewritten": sel.get("row_groups_rewritten", 0), "rows_deleted": sel.get("rows_deleted", 0), "check": s.z("table", "check", "-deep", T["table"]).get("problems")}
        out.write(json.dumps(rec) + "\n"); out.flush(); print(rec)
