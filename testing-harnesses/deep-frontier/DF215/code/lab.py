"""One round: a table with three generations goes to a second store at another location, generation by generation, in several ways.
lab.py ZEROS3 PIN WORK OUT.jsonl MONTH1.parquet MONTH2.parquet MONTH3.parquet [dev]"""
import concurrent.futures as cf, resource, shutil, sys
from tables import *
from spark_session import spark, metadata
from pyspark.sql.functions import lit

Z, PIN, W, OUT, *months = sys.argv[1:]
label = months.pop() if not months[-1].endswith(".parquet") else "held"
shutil.rmtree(W, ignore_errors=True)
os.makedirs(W)
T, HOME, AWAY = "j.ns.trips", "s3://lake/wh/ns/trips", "s3://other/copy/trips"
Q = "select count(*), sum(cast(round(total_amount*100) as bigint)), count(note) from "
SEL = "select PULocationID, count(*), sum(cast(round(tip_amount*100) as bigint)) from {} where payment_type=2 and trip_distance between 3 and 4 group by 1 order by 1"
src = Server(Z, W + "/src", 9201)
s3 = src.s3()
s3.create_bucket(Bucket="lake")
sp = spark(W, src.url)
sp.sql("create namespace j.ns")
rows = []


def cpu_children():
    r = resource.getrusage(resource.RUSAGE_CHILDREN)
    return r.ru_utime + r.ru_stime


def tree_bytes(client, bucket, prefix):
    n = {"data": 0, "metadata": 0}
    for p in client.get_paginator("list_objects_v2").paginate(Bucket=bucket, Prefix=prefix):
        for o in p.get("Contents", []):
            n["metadata" if "/metadata/" in o["Key"] else "data"] += o["Size"]
    return n


class Step:
    """Wall and CPU seconds: of the servers, of commands, and of the JVM or of this process."""
    def __init__(self, arm, gen, *servers):
        self.r, self.s, self.pid = dict(set=label, arm=arm, gen=gen), servers, sp._jvm.java.lang.ProcessHandle.current().pid()

    def cpus(self):
        f = open(f"/proc/{self.pid}/stat").read().rsplit(")", 1)[1].split()
        return sum(s.cpu() for s in self.s) + cpu_children() + (int(f[11]) + int(f[12])) / 100 + time.process_time()

    def __enter__(self):
        self.c, self.t = self.cpus(), time.time()
        return self.r

    def __exit__(self, *e):
        self.r.update(wall=round(time.time() - self.t, 3), cpu=round(self.cpus() - self.c, 2))
        rows.append(self.r)


def write(gen):
    if gen == 0:
        sp.read.parquet(months[0]).withColumn("note", lit(None).cast("string")).createOrReplaceTempView("src")
        sp.sql(f"create table {T} using iceberg partitioned by (payment_type) tblproperties('format-version'='2','write.delete.mode'='merge-on-read','write.update.mode'='merge-on-read','write.spark.accept-any-schema'='true') as select * from src")
    elif gen == 1:  # another month and a new partitioning
        sp.sql(f"alter table {T} add partition field bucket(4, PULocationID)")
        sp.read.parquet(months[1]).createOrReplaceTempView("src")
        sp.read.parquet(months[1]).writeTo(T).option("mergeSchema", "true").append()
        sp.sql(f"alter table {T} create tag second")
    else:  # a month whose files have another schema, deletes and corrections
        sp.read.parquet(months[2]).writeTo(T).option("mergeSchema", "true").append()
        sp.sql(f"alter table {T} set tblproperties ('write.spark.accept-any-schema'='false')")  # Spark updates no table that has it
        sp.sql(f"delete from {T} where trip_distance > 40")
        sp.sql(f"update {T} set note = 'checked' where fare_amount < -50")
    return metadata(sp, T)


def answers(con, md):
    return [con.sql(Q + f"iceberg_scan('{md}')").fetchall(), con.sql(SEL.format(f"iceberg_scan('{md}')")).fetchall()]


dst = {arm: Server(b, f"{W}/{arm}", p) for arm, b, p in (("table", Z, 9202), ("spark", Z, 9203), ("exact", Z, 9204), ("prefix", PIN, 9205), ("again", Z, 9206))}
for a, s in dst.items():
    for b in ("lake", "other", "x"):
        s.s3().create_bucket(Bucket=b)
home = duck(src)
con = {a: duck(s) for a, s in dst.items()}
prev = {}
for gen in range(3):
    md = write(gen)
    want = [[tuple(r) for r in sp.sql(Q + T).collect()], [tuple(r) for r in sp.sql(SEL.format(T)).collect()]]
    assert answers(home, md) == want
    n = tree_bytes(s3, "lake", "wh/ns/trips/")
    fresh = {k: n[k] - prev.get("n", {"data": 0, "metadata": 0})[k] for k in n}
    before = {a: du(s.store) for a, s in dst.items()}

    def done(r, arm, at, extra={}):
        ok = answers(con[arm], at) == want
        r.update(extra, new_data=fresh["data"], new_metadata=fresh["metadata"], store_grew=du(dst[arm].store) - before[arm], equal=ok)
        assert ok, r

    # 1. this work: one file, to another place
    f = f"{W}/t{gen}.tar"
    with Step("export", gen, src) as r:
        e = z3(Z, "iceberg", "export", "-endpoint", src.url, "-out", f, *(["-base", prev["f"]] if gen else []), md)
    with Step("table", gen, dst["table"]) as r:  # its time without the export's
        i = z3(Z, "iceberg", "import", "-endpoint", dst["table"].url, "-to", AWAY, f)[0]
    done(rows[-1], "table", i["metadata_location"], dict(file=e["file_bytes"], carried=e["bytes_in_export"], rewritten=i["bytes_rewritten"], table=e["bytes"]))
    v = z3(Z, "iceberg", "verify", "-endpoint", dst["table"].url, "-deep", i["metadata_location"])
    assert not v["problems"]
    # 2. the same file, to the place that it had
    with Step("exact", gen, src, dst["exact"]) as r:
        i = z3(Z, "iceberg", "import", "-endpoint", dst["exact"].url, f)[0]
    done(rows[-1], "exact", i["metadata_location"], dict(file=e["file_bytes"]))
    # 3. the pin: the prefix as a snapshot in an archive or a delta bundle, to the same place only
    g = f"{W}/p{gen}.zs3"
    with Step("prefix", gen, src, dst["prefix"]) as r:
        snap = subprocess.run([PIN, "snapshot", "create", "-endpoint", src.url, "s3://lake/wh/ns/trips"], env=ENV, capture_output=True, text=True, check=True).stdout.split()
        snap = next(x for x in snap if len(x) == 36 and x.count("-") == 4)
        subprocess.run([PIN, "bundle", "export", "-endpoint", src.url, "-snapshot", snap, "-out", g, *(["-base-snapshot", prev["snap"]] if gen else [])], env=ENV, check=True, capture_output=True)
        subprocess.run([PIN, "bundle", "import", "-endpoint", dst["prefix"].url, g, *(f"{W}/p{k}.zs3" for k in reversed(range(gen)))], env=ENV, check=True, capture_output=True)
        subprocess.run([PIN, "snapshot", "restore", "-endpoint", dst["prefix"].url, snap, "s3://lake/wh/ns/trips"], env=ENV, check=True, capture_output=True)
    done(rows[-1], "prefix", md, dict(file=os.path.getsize(g)))
    # 4. Iceberg's own procedure and a copy of the files that it lists
    d = dst["spark"].s3()
    with Step("spark", gen, src, dst["spark"]) as r:
        st = f"s3://lake/staging/{gen}"
        out = os.path.basename(md)
        try:
            x = sp.sql(f"call j.system.rewrite_table_path(table=>'ns.trips', source_prefix=>'{HOME}', target_prefix=>'{AWAY}', staging_location=>'{st}'" +
                       (f", start_version=>'{prev['v']}'" if gen else "") + ")").collect()[0]
            todo = []
            for o in s3.list_objects_v2(Bucket="lake", Prefix=x["file_list_location"].split("s3://lake/")[1])["Contents"]:
                todo += [l.split(",") for l in s3.get_object(Bucket="lake", Key=o["Key"])["Body"].read().decode().split()]

            def copy(p):
                b, k = p[0][5:].split("/", 1)
                body = s3.get_object(Bucket=b, Key=k)["Body"].read()
                b, k = p[1][5:].split("/", 1)
                d.put_object(Bucket=b, Key=k, Body=body)
                return len(body)
            with cf.ThreadPoolExecutor(8) as ex:
                r["carried"] = sum(ex.map(copy, todo))
        except Exception as err:
            r["failed"] = next((l for l in str(err).split("\n") if "exists" in l), str(err))[-300:]
    if "failed" not in rows[-1]:
        done(rows[-1], "spark", f"{AWAY}/metadata/{x['latest_version']}")
    # 5. without history: read and written again by the engine
    with Step("again", gen, src, dst["again"]) as r:
        from pyiceberg.table import StaticTable
        props = {"s3.endpoint": src.url, "s3.path-style-access": "true", "py-io-impl": "pyiceberg.io.pyarrow.PyArrowFileIO", "s3.region": "us-east-1"}
        a = StaticTable.from_metadata(md, props).scan().to_arrow()
        c = prev.get("cat") or catalog("again", dst["again"], W, "s3://other/wh")
        if gen == 0:
            c.create_namespace("ns")
        else:
            c.drop_table("ns.trips")
        t = c.create_table("ns.trips", a.schema)
        t.append(a)
    done(rows[-1], "again", t.metadata_location)
    prev = dict(n=n, f=f, snap=snap, v=out, cat=c)
# a table of its own in the same store
b0 = du(src.store)
with Step("clone", 2, src) as r:
    c = z3(Z, "iceberg", "clone", "-endpoint", src.url, md, "s3://lake/clone")
assert answers(home, c["metadata_location"]) == want
rows[-1].update(rewritten=c["bytes_rewritten"], table=c["bytes"], store_grew=du(src.store) - b0, equal=True)
with open(OUT, "a") as o:
    for r in rows:
        o.write(json.dumps(r) + "\n")
        print(json.dumps(r))
for s in (src, *dst.values()):
    s.stop()
os._exit(0)
