#!/usr/bin/env python3
"""readers.py WORK BIN PIN DIR: other readers of a selection (pyarrow's dataset, Polars, fastparquet; DuckDB is in lab.py), the plan with pyarrow's own
fragments, the whole command line, maintenance, and the pin's build on a store with facts and a selection."""
import shutil, sys, os
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from lab import *
import polars as pl, pyarrow.dataset as ds, pyarrow.fs as pafs, pyarrow.compute as pc, fastparquet

work, z, pin, d = sys.argv[1:5]
os.makedirs(work)
srv = Server(z, work + "/store", 9340)
put(srv, "lake", "t", d)
files = sorted(glob.glob(d + "/*.parquet"))
W = "fare_amount > 60 AND PULocationID IN (74, 75, 41, 95)"
E = (pc.field("fare_amount") > 60) & pc.field("PULocationID").isin([74, 75, 41, 95])
cols = ["lpep_pickup_datetime", "PULocationID", "fare_amount"]
want = pa.concat_tables([pq.read_table(f, columns=cols, filters=E) for f in files], promote_options="permissive").sort_by([(c, "ascending") for c in cols])
v = srv.open("s3://lake/t", W, cols)
s = v["members"][0]["selected"]
print("selection", {k: s[k] for k in ("files", "files_kept", "files_empty", "row_groups", "row_groups_kept", "source_bytes", "bytes")})
fs = pafs.S3FileSystem(access_key=KEY, secret_key=SECRET, region=REGION, endpoint_override="127.0.0.1:%d" % srv.port, scheme="http")
norm = lambda t: t.cast(want.schema).sort_by([(c, "ascending") for c in cols])
names = [v["bucket"] + "/" + o["Key"] for o in srv.s3.list_objects_v2(Bucket=v["bucket"])["Contents"]]
got = pa.concat_tables([ds.dataset(n, filesystem=fs, format="parquet").to_table(columns=cols, filter=E) for n in names], promote_options="permissive")
assert norm(got).equals(want), (got.num_rows, want.num_rows)
print("pyarrow", got.num_rows, "rows")
o = {"aws_access_key_id": KEY, "aws_secret_access_key": SECRET, "aws_region": REGION, "endpoint_url": srv.url, "aws_allow_http": "true"}
got = pa.concat_tables([pl.scan_parquet("s3://" + n, storage_options=o).filter((pl.col("fare_amount") > 60) & pl.col("PULocationID").is_in([74, 75, 41, 95])).collect().to_arrow() for n in names], promote_options="permissive")
assert norm(got).equals(want)
print("polars", got.num_rows, "rows")
out = work + "/copy"
srv.cli("view", "copy", "-out", out, v["view"])
n = 0
for f in sorted(glob.glob(out + "/t/*.parquet")):
    x = fastparquet.ParquetFile(f).to_pandas()
    n += int(((x.fare_amount > 60) & x.PULocationID.isin([74, 75, 41, 95])).sum())
    m = pq.ParquetFile(f)
    assert m.metadata.num_row_groups == 0 or all(m.metadata.row_group(0).column(i).total_compressed_size > 0 for i in range(m.metadata.num_columns))
    pq.read_table(f, page_checksum_verification=True)
assert n == want.num_rows, n
print("fastparquet of a copy", n, "rows")
# the plan alone, with the original files
plan = [json.loads(l) for l in srv.cli("view", "plan", v["view"]).stdout.splitlines()]
got = []
for p in plan:
    if p["state"] == "rows":
        frag = next(ds.dataset("lake/" + p["path"], filesystem=fs, format="parquet").get_fragments())
        got.append(frag.subset(row_group_ids=p["keep"]).to_table(columns=cols, filter=E))
got = pa.concat_tables(got, promote_options="permissive")
assert norm(got).equals(want)
print("pyarrow with the plan's row groups", got.num_rows, "rows")
# view run, a capture, both forms of a member at one instant
r = srv.cli("view", "run", "-columns", "PULocationID", "-where", W, "-of", "sel", "raw=s3://lake/t", "sel=s3://lake/t", "--", sys.executable, "-c",
            "import boto3,os;c=boto3.client('s3');l=c.list_objects_v2(Bucket=os.environ['ZEROS3_VIEW_BUCKET'])['Contents'];print(sum(x['Key'].startswith('raw/') for x in l),sum(x['Key'].startswith('sel/') for x in l))")
print("run", r.stdout.strip())
assert r.stdout.split()[0] == str(len(files))
series = json.loads(srv.cli("capture", "create", "-name", "c", "docs=s3://lake/t").stdout)["series"]
c = json.loads(srv.cli("view", "open", "-where", W, "-of", "docs", "capture:" + series).stdout)
assert c["members"][0]["selected"]["row_groups_kept"] == s["row_groups_kept"]
for a in (["-where", "x = 1"], ["-where", "fare_amount >"], ["-columns", "nope"], ["-where", "fare_amount > 1", "-of", "u"]):
    r = srv.cli("view", "open", *a, "t=s3://lake/t", ok=False)
    assert r.returncode, a
    print("refused:", r.stderr.strip())
listing = {o["Key"]: o["ETag"] for o in srv.s3.list_objects_v2(Bucket=v["bucket"])["Contents"]}
srv.stop()


def run(b, *a, ok=True):
    r = subprocess.run([b, *a], env=ENV, capture_output=True, text=True)
    print(os.path.basename(b), *a[:2], "exit", r.returncode, (r.stderr or r.stdout).strip().splitlines()[-1:][:1])
    assert not ok or r.returncode == 0, r.stderr
    return r


st = work + "/store"
print("facts", {f: os.path.getsize(f) for f in glob.glob(st + "/plan-cache/facts*")})
run(z, "verify", "-store", st, "-deep")
run(z, "gc", "-store", st, "-apply")
run(z, "repack", "-store", st, "-apply", ok=False)
run(pin, "verify", "-store", st)
old = Server(pin, st, 9341)  # it serves the store and leaves the views alone
try:
    old.s3.list_objects_v2(Bucket=v["bucket"])
    raise SystemExit("the pin shows a selection as something else")
except Exception as e:
    print("pin:", str(e)[:90])
assert old.s3.get_object(Bucket="lake", Key="t/" + os.path.basename(files[0]))["ContentLength"] == os.path.getsize(files[0])
r = subprocess.run([z, "view", "open", "-endpoint", old.url, "-where", W, "t=s3://lake/t"], env=ENV, capture_output=True, text=True)
print("new client, old server:", r.returncode, r.stderr.strip()[:150])
assert r.returncode
old.stop()
shutil.copytree(st, st + "2")
run(pin, "handoff", "move", "-store", st + "2", "-dest", work + "/moved")
srv = Server(z, st, 9342)
assert {o["Key"]: o["ETag"] for o in srv.s3.list_objects_v2(Bucket=v["bucket"])["Contents"]} == listing
srv.end(v)
print("ok")
