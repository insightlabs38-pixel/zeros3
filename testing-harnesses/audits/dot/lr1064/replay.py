"""The pinned reader runs real SQL against genuine local synthetic Parquet files."""
from datetime import datetime,timezone
import hashlib,io,json,sys,tempfile
from pathlib import Path

here=Path(__file__).resolve().parent
sys.path.insert(0,str(here.parent/"lr1012"))
from trace import unpack

def main(root):
    for spec in (here.parent/"lr1018/reader.json",here.parent/"lr1012/fsspec.json"):
        unpack(root,json.loads(spec.read_text()))
    import duckdb
    import fsspec
    assert duckdb.__version__=="2.0.1"
    writers=duckdb.connect()
    writers.execute("set threads=1")
    writers.execute("""
    CREATE TABLE spans AS
    SELECT sha256('trace/'||i)[:32] trace_id,
           sha256('span/'||d||'/'||i||'/'||j)[:16] span_id,
           timestamp '2026-12-01' + d * interval 1 day + (j*500+i) * interval 1 second AS start_time,
           'event-'||j%17 name,
           CASE WHEN j%4=0 THEN 'GENERATION' ELSE 'TOOL' END type,
           repeat(sha256('input/'||d||'/'||i||'/'||j),8)||repeat('stable_input_tag,',16) input,
           repeat(sha256('output/'||d||'/'||i||'/'||j),6)||repeat('stable_output_tag,',13) output,
           concat('{"provider":"demo","kind":', j % 5, '}') AS attrs,
           d::INTEGER day_no
    FROM range(2) days(d), range(500) traces(i), range(89) steps(j)
    WHERE j < CASE WHEN i=17 THEN 89 ELSE 28 END
    """)
    columns="trace_id,span_id,start_time,name,type,input,output,attrs"
    layouts=("arrival","within-file","cluster-day")
    files={}
    total={}
    for layout in layouts:
        total[layout]=0
        for d in range(2):
            n=writers.execute("select count(*) from spans where day_no=?",[d]).fetchone()[0]
            for j in range(4):
                lo=n*j//4; hi=n*(j+1)//4
                order="trace_id,start_time" if layout=="cluster-day" else "start_time"
                seq=f"SELECT {columns} FROM spans WHERE day_no={d} ORDER BY {order} LIMIT {hi-lo} OFFSET {lo}"
                if layout=="within-file":seq=f"SELECT * FROM ({seq}) ORDER BY trace_id,start_time"
                p=root/f"{layout}-{d}-{j}.parquet"
                writers.execute(f"COPY ({seq}) TO '{p}' (FORMAT PARQUET, COMPRESSION ZSTD, ROW_GROUP_SIZE 2048)")
                s=p.read_bytes()
                assert s[:4]==b"PAR1" and s[-4:]==b"PAR1"
                files[p.name]=s; total[layout]+=len(s)
    class Tape(io.BytesIO):
        def __init__(self,data,key,log):
            super().__init__(data)
            self.size=len(data);self.key=key;self.log=log
        def read(self,n=-1):
            off=self.tell(); got=super().read(n)
            if got:self.log.append((self.key,off,len(got)))
            return got
        def readinto(self,b):
            off=self.tell(); n=super().readinto(b)
            if n:self.log.append((self.key,off,n))
            return n
    class Source(fsspec.AbstractFileSystem):
        protocol="spurshape"
        cachable=False
        def __init__(self):
            super().__init__();self.log=[]
        def name(self,p):
            return self._strip_protocol(p).lstrip("/")
        def info(self,p,**kw):
            name=self.name(p)
            if name not in files:raise FileNotFoundError(name)
            return dict(name=name,size=len(files[name]),type="file")
        def modified(self,p):
            self.info(p);return datetime(2026,12,1,tzinfo=timezone.utc)
        created=modified
        def ls(self,p,detail=True,**kw):
            q=self.info(p)
            return [q if detail else q["name"]]
        def _open(self,p,mode="rb",**kw):
            assert mode=="rb";name=self.name(p);self.info(p)
            return Tape(files[name],name,self.log)
    def measure(projection,where,order,day):
        oracle=writers.execute(f"SELECT {projection} FROM spans WHERE {where} {order}").fetchall()
        signature=hashlib.sha256(repr(oracle).encode()).hexdigest()
        for layout in layouts:
            fs=Source();conn=duckdb.connect();conn.execute("set threads=1")
            conn.register_filesystem(fs)
            paths=[f"spurshape://{layout}-{day}-{i}.parquet" for i in range(4)]
            got=conn.execute(f"SELECT {projection} FROM read_parquet({paths!r}) WHERE {where} {order}").fetchall()
            assert got==oracle,(layout,len(got),len(oracle))
            conn.close()
            page_assign=set();footer=0
            for key,start,n in fs.log:
                assert 0<=start and n>0 and start+n<=len(files[key])
                for ix in range(start//16384,(start+n-1)//16384+1):
                    page_assign.add((key,ix))
                b=files[key]; foot=int.from_bytes(b[-8:-4],"little")
                footer+=max(0,start+n-max(start,len(b)-8-foot))
            yield dict(layout=layout, rows=len(got), sig=signature, file_reads=len(fs.log),
                       demand=sum(n for _,_,n in fs.log), footer_demand=footer,
                       unique16k_bytes=sum(min(16384,len(files[k])-ix*16384) for k,ix in page_assign),
                       encoded_bytes=total[layout],
                       footer_probe_caveat="Demand at file interface, no network or block-device claim")
    for day in range(2):
        t0=f"2026-12-{day+1:02d}";t1=f"2026-12-{day+2:02d}"
        date=f"start_time >= timestamp '{t0}' AND start_time < timestamp '{t1}'"
        for i in (17,173):
            tid=writers.execute("select sha256('trace/'||?)[:32]",[i]).fetchone()[0]
            for variant,columnsQ in (("full",columns),("projected","input,output,span_id,name,type,start_time")):
                for row in measure(columnsQ,date+f" AND trace_id='{tid}'","ORDER BY span_id",day):
                    print(json.dumps(dict(day=day,query=variant,id=i,**row)))
        for row in measure("type,count(*) AS n,sum(length(input)) AS l",date,"GROUP BY type ORDER BY type",day):
            print(json.dumps(dict(day=day,query="analytics",id=None,**row)))
    writers.close()

if __name__=="__main__":
    with tempfile.TemporaryDirectory(prefix="spurtrace-lr1064-") as p:main(Path(p))
