# Makes testdata/df212/pyiceberg.tar.gz: a table written by pyiceberg into a warehouse, and what pyiceberg says of each of its states.
# usage: fixture.py OUT.tar.gz     (pyiceberg 0.12.0, pyarrow 27.0.0)
import sys, os, json, tarfile, tempfile, datetime as dt, decimal, pyarrow as pa
from pyiceberg.catalog.sql import SqlCatalog
from pyiceberg.transforms import DayTransform, BucketTransform, TruncateTransform
from pyiceberg.types import LongType, StringType
from pyiceberg.expressions import EqualTo
d = tempfile.mkdtemp(); os.makedirs(d + "/wh")
c = SqlCatalog("c", uri="sqlite://", warehouse="file://" + d + "/wh"); c.create_namespace("n")
s = pa.schema([("id", pa.int32()), ("at", pa.timestamp("us", tz="UTC")), ("city", pa.string()), ("price", pa.decimal128(9, 2)), ("tags", pa.list_(pa.string()))])
def rows(lo, n, day):
    t = dt.datetime(2024, 1, day, 5, tzinfo=dt.timezone.utc)
    return pa.table({"id": range(lo, lo + n), "at": [t + dt.timedelta(minutes=i) for i in range(n)], "city": ["Łódź" if i % 5 else None for i in range(n)],
                     "price": [decimal.Decimal(i - 3) / 4 for i in range(n)], "tags": [["a"] * (i % 3) for i in range(n)]}, schema=s)
t = c.create_table("n.t", schema=s)
with t.update_spec() as u: u.add_field("at", DayTransform(), "day"); u.add_field("city", TruncateTransform(2), "ci")
t.append(rows(0, 20, 1)); t.append(pa.concat_tables([rows(20, 10, 2), rows(30, 10, 3)]))
with t.update_schema() as u: u.update_column("id", LongType()); u.rename_column("city", "town"); u.add_column("note", StringType())
with t.update_spec() as u: u.add_field("id", BucketTransform(4), "b")
t.manage_snapshots().create_tag(t.current_snapshot().snapshot_id, "old").commit()
new = t.schema().as_arrow()
t.append(pa.table({"id": [100, 101], "at": [dt.datetime(2024, 2, 1, tzinfo=dt.timezone.utc)] * 2, "town": ["x", None], "price": [None, decimal.Decimal("1.25")], "tags": [None, ["b"]], "note": ["n", None]}, schema=new.remove_metadata() if False else pa.schema([(f.name, f.type) for f in new])))
t.delete(EqualTo("id", 5))
base = "file://" + d + "/wh"
want = []
for h in t.history():
    f = t.inspect.files(snapshot_id=h.snapshot_id).to_pylist()
    want.append({"snapshot": h.snapshot_id, "rows": t.scan(snapshot_id=h.snapshot_id).to_arrow().num_rows,
                 "files": sorted([x["file_path"].rsplit("/", 1)[1], x["record_count"], x["file_size_in_bytes"]] for x in f)})
with tarfile.open(sys.argv[1], "w:gz") as z:
    for r, _, fs in os.walk(d + "/wh"):
        for f in fs:
            if f.startswith("."): continue
            p = os.path.join(r, f); b = open(p, "rb").read()
            z.add(p, os.path.relpath(p, d))
    json.dump({"base": base, "metadata": t.metadata_location, "states": want}, open(d + "/want.json", "w")); z.add(d + "/want.json", "want.json")
