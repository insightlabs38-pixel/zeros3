"""Capture real DuckDB file reads, then price footer placements, not device or HTTP behavior."""
from datetime import datetime, timezone
import hashlib
import io
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import zipfile

here=Path(__file__).resolve().parent
ma=here.parent / "ma4204"

def digest(x):
    return hashlib.sha256(x).hexdigest()

def load(p):
    return json.loads(p.read_text())

def unpack(d,meta):
    wheel=d/meta["filename"]
    subprocess.run(["curl","-fsSL","--max-time","30","--max-filesize",str(meta["size"]),meta["url"],"-o",str(wheel)],check=True)
    raw=wheel.read_bytes()
    assert len(raw)==meta["size"] and digest(raw)==meta["sha256"]
    target=d/(wheel.name+".unpacked")
    with zipfile.ZipFile(wheel) as z:
        assert sum(x.file_size for x in z.infolist())<150_000_000
        assert all(not Path(x.filename).is_absolute() and ".." not in Path(x.filename).parts for x in z.infolist())
        z.extractall(target)
    sys.path.insert(0,str(target))

def layouts(body):
    yield "unsplit", [(0,body+8)]
    yield "body-inline8", [(0,body)]
    for width in (16384,65536):
        for suffix in (False,True):
            cut=list(range(body%width if suffix else 0,body,width))
            ends=sorted(set([0,*cut,body]))
            yield ("end" if suffix else "start")+str(width),list(zip(ends,ends[1:]))

def price(reads, total, foot_len, spans):
    foot0=total-8-foot_len
    touched=set()
    per_read=0
    bytes_cold=0
    foot_demand=0
    for o,n in reads:
        lo=max(o-foot0,0)
        hi=min(o+n-foot0,foot_len+8)
        if hi<=lo:
            continue
        foot_demand+=hi-lo
        got=[i for i,(a,b) in enumerate(spans) if a<hi and b>lo]
        per_read+=len(got)
        bytes_cold+=sum(spans[i][1]-spans[i][0] for i in got)
        touched.update(got)
    return dict(demand=foot_demand,cold_bytes=bytes_cold,cold_frames=per_read,
                union_bytes=sum(spans[i][1]-spans[i][0] for i in touched),union_frames=len(touched))

def run(tmp):
    dm=load(Path(sys.argv[1]) if len(sys.argv)>1 else ma/"writer.json")
    fm=load(here/"fsspec.json")
    for m in (dm,fm):
        unpack(tmp,m)
    import duckdb
    import fsspec
    assert duckdb.__version__==dm["version"] and fsspec.__version__==fm["version"]

    class File(io.BytesIO):
        def __init__(self, source, log):
            super().__init__(source)
            self.size=len(source)
            self.log=log
        def read(self, n=-1):
            offset=self.tell()
            got=super().read(n)
            if got:
                self.log.append((offset,len(got)))
            return got
        def readinto(self, buf):
            offset=self.tell()
            n=super().readinto(buf)
            if n:
                self.log.append((offset,n))
            return n

    class TraceFS(fsspec.AbstractFileSystem):
        protocol="auditrange"
        cachable=False
        def __init__(self,data):
            super().__init__()
            self.data=data
            self.log=[]
        def _name(self,path):
            return self._strip_protocol(path).lstrip("/")
        def info(self,path,**kwargs):
            if self._name(path)!="file.parquet":
                raise FileNotFoundError(path)
            return {"name":"file.parquet","size":len(self.data),"type":"file"}
        def modified(self,path):
            self.info(path)
            return datetime(2026,12,16,tzinfo=timezone.utc)
        def created(self,path):
            return self.modified(path)
        def ls(self,path,detail=True,**kwargs):
            return [self.info(path)] if detail else [self.info(path)["name"]]
        def _open(self,path,mode="rb",**kwargs):
            if mode!="rb":
                raise ValueError(mode)
            self.info(path)
            return File(self.data,self.log)

    for fixture in load(ma/"manifest.json"):
        f=ma/"data"/fixture["file"]
        raw=f.read_bytes()
        assert len(raw)==fixture["size"] and digest(raw)==fixture["sha256"] and raw[-4:]==b"PAR1"
        body=int.from_bytes(raw[-8:-4],"little")
        assert 65536<body<len(raw)-8
        q=fixture["columns"]
        def agg(cols):return ",".join(f"sum(c{i:04d})" for i in cols)
        queries={
          "metadata":"SELECT count(*) FROM {source}",
          "one-first":f"SELECT {agg([0])} FROM {{source}}",
          "one-last":f"SELECT {agg([q-1])} FROM {{source}}",
          "scatter-eight":f"SELECT {agg(range(0,q,q//8))} FROM {{source}}",
          "wide-all":f"SELECT {agg(range(q))} FROM {{source}}",
          "selective":f"SELECT {agg([q-1])} FROM {{source}} WHERE c0000=3",
        }
        for profile in ("default", "prefetch-off", "prefetch-on"):
            for name,sql in queries.items():
                with duckdb.connect() as db:
                    db.execute("SET threads=1")
                    if profile=="prefetch-off":
                        db.execute("SET disable_parquet_prefetching=true")
                    if profile=="prefetch-on":
                        db.execute("SET disable_parquet_prefetching=false")
                        # v1.4 gates all-file prefetch separately; v2.0 also
                        # prefetches seekable local files by default.
                        if db.execute("SELECT count(*) FROM duckdb_settings() WHERE name='prefetch_all_parquet_files'").fetchone()[0]:
                            db.execute("SET prefetch_all_parquet_files=true")
                    fs=TraceFS(raw)
                    db.register_filesystem(fs)
                    a=db.execute(sql.format(source="read_parquet('auditrange://file.parquet')")).fetchall()
                    b=db.execute(sql.format(source="read_parquet(?)"),[str(f)]).fetchall()
                    assert a==b and fs.log and all(0<=o<o+n<=len(raw) for o,n in fs.log)
                    choices={kind:price(fs.log,len(raw),body,spans) for kind,spans in layouts(body)}
                    assert choices["unsplit"]["demand"]>=8
                    print(json.dumps(dict(fixture=f.name,columns=q,query=name,profile=profile,parquet_footer=body,
                                          source_bytes=sum(n for _,n in fs.log),source_calls=len(fs.log),source=fs.log,
                                          output_sha=digest(json.dumps(a).encode()),layouts=choices),separators=(",",":")))

if __name__=="__main__":
    with tempfile.TemporaryDirectory(prefix="lr1012-") as tmp:
        run(Path(tmp))
