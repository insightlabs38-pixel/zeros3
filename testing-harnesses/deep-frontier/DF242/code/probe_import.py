import sys, json, subprocess
from lib import *
s = Srv(9423, "/home/user/lab/st-imp", sys.argv[1])
import s3fs
fs = s3fs.S3FileSystem(key=A, secret=K, client_kwargs={"endpoint_url": s.ep, "region_name": "us-east-1"}); fs.mkdir("lake")
r = subprocess.run([s.bin, "iceberg", "import", "-endpoint", s.ep, "/home/user/zeros3/testdata/df215/v2.tar"], capture_output=True, text=True); print(r.stdout[-600:], r.stderr[-400:])
src = json.loads(r.stdout)[-1]["metadata_location"]
t = s.z("table", "import", src); print({k: t[k] for k in ("table", "status", "snapshot_id")})
T = t["table"]
print("check", s.z("table", "check", "-deep", T))
f = s.z("table", "files", T); print("plan", f["plan"])
from pyiceberg.table import StaticTable
props = {"s3.endpoint": s.ep, "s3.access-key-id": A, "s3.secret-access-key": K, "s3.region": "us-east-1"}
a = StaticTable.from_metadata(src, properties=props).scan().to_arrow()
b = StaticTable.from_metadata(t["metadata"], properties=props).scan().to_arrow()
print("source rows", len(a), "native rows", len(b), "equal", a.sort_by([(c, "ascending") for c in a.column_names[:3]]).equals(b.sort_by([(c, "ascending") for c in b.column_names[:3]])))
fk = s.z("table", "fork", T); print("fork", fk["table"]); print("fork check", s.z("table", "check", "-deep", fk["table"]))
c = StaticTable.from_metadata(fk["metadata"], properties=props).scan().to_arrow(); print("fork rows", len(c))
