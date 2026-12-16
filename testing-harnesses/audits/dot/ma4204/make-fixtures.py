"""Generate two genuine wide-schema DuckDB Parquet files with pinned writer."""
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import zipfile

here=Path(__file__).resolve().parent
meta=json.loads((here/"writer.json").read_text())
data=here/"data"
data.mkdir(exist_ok=True)
def hashfile(p):
    return hashlib.sha256(p.read_bytes()).hexdigest()
def good(f,manifest):
    return f.is_file() and f.stat().st_size==manifest["size"] and hashfile(f)==manifest["sha256"]
pin=here/"manifest.json"
if pin.exists() and "--pin" not in sys.argv and "--rebuild" not in sys.argv:
    wanted=json.loads(pin.read_text())
    if all(good(data/r["file"],r) for r in wanted):
        for r in wanted: print(r["file"],r["columns"],r["size"],r["sha256"])
        raise SystemExit
with tempfile.TemporaryDirectory(prefix="ma4162-writer-") as tmp:
    d=Path(tmp)
    pkg=d/meta["filename"]
    subprocess.run(["curl","-fsSL","--max-time","30","--max-filesize",str(meta["size"]),
                    meta["url"],"-o",str(pkg)],check=True)
    assert good(pkg,meta)
    with zipfile.ZipFile(pkg) as z:
        assert sum(x.file_size for x in z.infolist())<150_000_000
        assert all(not Path(x.filename).is_absolute() and ".." not in Path(x.filename).parts for x in z.infolist())
        z.extractall(d/"wheel")
    sys.path.insert(0,str(d/"wheel"))
    import duckdb
    assert duckdb.__version__==meta["version"]
    db=duckdb.connect()
    db.execute("SET threads=1")
    panels=[]
    for cols,rows in ((192,16385),(768,4097)):
        names=[]
        for c in range(cols):
            v=f"((i*{13+c%97}+{3*c+19})%{73+c%59})"
            v=f"CASE WHEN (i+{c})%{19+c%7}=0 THEN NULL ELSE {v} END"
            names.append(f"CAST({v} AS INTEGER) AS c{c:04}")
        path=data/f"duckdb-late-metadata-{cols}.parquet"
        temp=d/path.name
        query=f"SELECT {','.join(names)} FROM range({rows}) t(i) ORDER BY i"
        db.execute(f"COPY ({query}) TO '{temp}' (FORMAT PARQUET, COMPRESSION SNAPPY, ROW_GROUP_SIZE 2048)")
        assert db.execute(f"SELECT count(*) FROM read_parquet('{temp}')").fetchone()==(rows,)
        observed=db.execute(f"SELECT * FROM read_parquet('{temp}') LIMIT 0").description
        assert len(observed)==cols
        path.write_bytes(temp.read_bytes())
        panels.append(dict(file=path.name,columns=cols,rows=rows,size=path.stat().st_size,sha256=hashfile(path)))
payload=json.dumps(panels,indent=2)+"\n"
if "--pin" in sys.argv:pin.write_text(payload)
else:assert pin.read_text()==payload
print(payload,end="")
