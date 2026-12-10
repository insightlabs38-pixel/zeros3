from pathlib import Path
from importlib.metadata import version
import hashlib, tarfile, os, struct
import rocksdict as r

assert version("rocksdict")=="0.3.28"
base=Path(__file__).resolve().parent
src=Path(os.environ.get("MA869_ARCHIVES", str(base.parent/"ma849"/"archives")))
for line in (base/"inputs.tsv").read_text().splitlines():
    family,upstream,tag,pin=line.split("\t")
    inp=src/(tag+".tar.gz")
    print("input",family,upstream,tag,pin,hashlib.sha256(inp.read_bytes()).hexdigest())
    with tarfile.open(inp,"r:gz") as t:
        names=sorted((m.name.partition("/")[2].encode(),m) for m in t if m.isfile() and 0<m.size<=1<<20)
        assert names and len(names)==len({x[0] for x in names})
        rows=[]
        for name,m in names:
            f=t.extractfile(m); assert f is not None
            k=0
            while part:=f.read(512):
                rows.append((name+b"\0"+struct.pack(">I",k),part))
                k+=1
    assert sorted(rows)==rows and rows
    for block in (4096,16384):
        path=base/"data"/f"{family}_{tag}_{block}.sst"
        if path.exists():path.unlink()
        o=r.Options(raw_mode=True); b=r.BlockBasedOptions()
        b.set_block_size(block); b.set_format_version(5)
        o.set_block_based_table_factory(b); o.set_compression_type(r.DBCompressionType.snappy())
        w=r.SstFileWriter(o); w.open(str(path))
        for k,v in rows:w[k]=v
        w.finish()
        assert w.file_size()==path.stat().st_size
        print("output",path.name,len(rows),path.stat().st_size,hashlib.sha256(path.read_bytes()).hexdigest())
