"""Deterministic mixed scalar and repeated columns using the MA4204-pinned writer."""
import hashlib, json, subprocess, sys, tempfile, zipfile
from pathlib import Path
d = Path(__file__).resolve().parent
pin = d/'fixture.json'
data = d/'data'/'duckdb-wide-mixed.parquet'
writer = json.loads((d.parent/'ma4204'/'writer.json').read_text())
def meta(f):
    return {'size': f.stat().st_size, 'sha256': hashlib.sha256(f.read_bytes()).hexdigest()}
if pin.exists() and data.exists() and meta(data) == json.loads(pin.read_text()):
    raise SystemExit
if not pin.exists() and '--pin' not in sys.argv:
    raise SystemExit('missing previously authenticated output identity')
data.parent.mkdir(exist_ok=True)
with tempfile.TemporaryDirectory(prefix='ma4304-writer-') as folder:
    p = Path(folder)
    pkg = p/writer['filename']
    subprocess.run(['curl','-fsSL','--max-time','30','--max-filesize',str(writer['size']),writer['url'],'-o',str(pkg)],check=True)
    assert meta(pkg) == {k:writer[k] for k in ('size','sha256')}
    with zipfile.ZipFile(pkg) as z:
        assert sum(x.file_size for x in z.infolist()) < 150_000_000
        assert all(not Path(x.filename).is_absolute() and '..' not in Path(x.filename).parts for x in z.infolist())
        z.extractall(p/'wheel')
    sys.path.insert(0,str(p/'wheel'))
    import duckdb
    assert duckdb.__version__ == writer['version']
    con = duckdb.connect()
    con.execute('SET threads=1')
    target = p/data.name
    fields=[]
    for c in range(192):
        v=f"((i*{13+c%97}+{3*c+19})%{73+c%59})"
        v=f"CASE WHEN (i+{c})%{19+c%7}=0 THEN NULL ELSE {v} END"
        fields.append(f"CAST({v} AS INTEGER) AS c{c:04}")
    fields.append("list_transform(range(12), x -> CAST(hash(i*53+x) % 2147483647 AS INTEGER)) AS nested")
    con.execute(f"""COPY (SELECT {','.join(fields)}
        FROM range(16385) t(i) ORDER BY i)
        TO '{target}' (FORMAT PARQUET, COMPRESSION SNAPPY, ROW_GROUP_SIZE 2048)""")
    assert con.execute(f"SELECT count(*) FROM read_parquet('{target}')").fetchone() == (16385,)
    assert len(con.execute(f"SELECT * FROM read_parquet('{target}') LIMIT 0").description)==193
    out = json.dumps(meta(target),sort_keys=True)+'\n'
    if pin.exists(): assert out == pin.read_text()
    else: pin.write_text(out)
    data.write_bytes(target.read_bytes())
