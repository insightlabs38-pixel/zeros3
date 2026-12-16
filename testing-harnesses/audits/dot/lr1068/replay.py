"""Real reader geometry after late-tail writes; exact original rows verified."""
from datetime import datetime,timezone
import hashlib,io,json,tempfile
from pathlib import Path

here=Path(__file__).resolve().parent
prior=here.parent/"lr1066/replay.py"

def main(d):
    text=prior.read_text()
    spot="            prior={x[2] for x in old}"
    assert text.count(spot)==1
    text=text.replace(spot,"            variants_for_query.append((shape,label,[x[0] for x in new]))\n"+spot)
    # Fixture producer prints separate write receipts; this stage emits only reads.
    text=text.replace("            print(json.dumps(dict(shape=shape,layout=label,rows=len(got),touched=touched,","            record_fixture(dict(shape=shape,layout=label,rows=len(got),touched=touched,")
    text=text.replace("encode_ns=sum(x[3] for x in fresh),paths=len(new))))","encode_ns=sum(x[3] for x in fresh),paths=len(new)))")
    space={"__file__":str(prior),"__name__":"pinned_producer","variants_for_query":[],"record_fixture":lambda _:None}
    exec(compile(text,str(prior),"exec"),space)
    space["main"](d)
    space["unpack"](d,json.loads((here.parent/"lr1012/fsspec.json").read_text()))
    import fsspec
    import duckdb
    assert duckdb.__version__=="2.0.1"
    files={}
    class Tape(io.BytesIO):
        def __init__(self,data,name,log):
            super().__init__(data);self.name=name;self.size=len(data);self.log=log
        def read(self,n=-1):
            p=self.tell();got=super().read(n)
            if got:self.log.append((self.name,p,len(got)))
            return got
        def readinto(self,s):
            p=self.tell();got=super().readinto(s)
            if got:self.log.append((self.name,p,got))
            return got
    class FS(fsspec.AbstractFileSystem):
        protocol="latetrace"
        cachable=False
        def __init__(self):super().__init__();self.log=[]
        def info(self,path,**kw):
            p=self._strip_protocol(path).lstrip("/")
            if p not in files:raise FileNotFoundError(p)
            return dict(name=p,size=len(files[p]),type="file")
        def _open(self,path,mode="rb",**kw):
            p=self.info(path)["name"];assert mode=="rb";return Tape(files[p],p,self.log)
        def ls(self,path,detail=True,**kw):
            m=self.info(path);return [m if detail else m["name"]]
        def modified(self,p):
            self.info(p);return datetime(2026,12,1,tzinfo=timezone.utc)
        created=modified
    local=duckdb.connect();local.execute("set threads=1")
    def qpath(p):return "'"+str(p).replace("'","''")+"'"
    def loaded(ps):return "read_parquet(["+",".join(qpath(x) for x in ps)+"])"
    basevars={(a,b):p for a,b,p in space["variants_for_query"]}
    for shape in ("localized","spread"):
        base=basevars[(shape,"append-tail")]
        assert len(base)==5
        splits=[]
        for i in range(8):
            out=d/f"{shape}-microtail-{i}.parquet"
            local.execute(f"COPY (SELECT * FROM {loaded(base[-1:])} ORDER BY start_time,span_id LIMIT 8 OFFSET {8*i}) TO {qpath(out)} (FORMAT PARQUET, COMPRESSION ZSTD)")
            splits.append(out)
        variants={k:basevars[(shape,k)] for k in ("append-tail","rank-recluster","fixed-prefix")}
        variants["append-eight-tail-files"]=base[:4]+splits
        reader=loaded(base)
        warm=local.execute(f"SELECT trace_id FROM {reader} GROUP BY trace_id HAVING count(*)>28 ORDER BY trace_id LIMIT 1").fetchone()[0]
        untouched=local.execute(f"SELECT trace_id FROM {reader} GROUP BY trace_id HAVING count(*)=28 ORDER BY trace_id LIMIT 1").fetchone()[0]
        for label,w in (("late-hit",warm),("unchanged-hit",untouched),("absent","0"*32)):
            oracle=local.execute(f"SELECT * FROM {reader} WHERE trace_id=? ORDER BY span_id",[w]).fetchall()
            assert len(oracle)=={"late-hit":36,"unchanged-hit":28,"absent":0}[label]
            for mode,paths in variants.items():
                files.clear();files.update({p.name:p.read_bytes() for p in paths})
                fs=FS();con=duckdb.connect();con.execute("set threads=1");con.register_filesystem(fs)
                targets=["latetrace://"+p.name for p in paths]
                rows=con.execute(f"SELECT * FROM read_parquet({targets!r}) WHERE trace_id=? ORDER BY span_id",[w]).fetchall();con.close()
                assert rows==oracle
                total=0;foot=0
                for name,p,m in fs.log:
                    b=files[name];assert 0<=p and m>0 and p+m<=len(b)
                    total+=m;f=len(b)-8-int.from_bytes(b[-8:-4],"little")
                    foot+=max(0,p+m-max(f,p))
                print(json.dumps(dict(shape=shape,mode=mode,query=label,files=len(paths),calls=len(fs.log),bytes=total,footer=foot,rows=len(rows),checksum=hashlib.sha256(repr(rows).encode()).hexdigest())))
    local.close()

if __name__=="__main__":
    with tempfile.TemporaryDirectory(prefix="latetrace-lr1068-") as d:main(Path(d))
