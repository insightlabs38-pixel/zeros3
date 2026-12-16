"""Quote exact Parquet output rewrites under late arrivals, not backend billing."""
import hashlib,json,sys,tempfile,time
from pathlib import Path
here=Path(__file__).resolve().parent
sys.path.insert(0,str(here.parent/"lr1012"))
from trace import unpack

def main(dir):
    unpack(dir,json.loads((here.parent/"lr1018/reader.json").read_text()))
    import duckdb
    assert duckdb.__version__=="2.0.1"
    c=duckdb.connect();c.execute("set threads=1")
    c.execute("""
      CREATE TABLE base AS
      WITH traces AS (
        SELECT i, sha256('trace/'||i)[:32] trace_id FROM range(500) t(i)
      )
      SELECT trace_id,sha256('span/'||i||'/'||j)[:16] span_id,
             timestamp '2026-12-01' + (j*500+i) * interval 1 second AS start_time,
             repeat(sha256('input/'||i||'/'||j),8)||repeat('stable_input_tag,',16) input,
             repeat(sha256('output/'||i||'/'||j),6)||repeat('stable_output_tag,',13) output,
             instr('0123456789abcdef',trace_id[1])%4 bucket
      FROM traces,range(28) stages(j)
    """)
    fields="trace_id,span_id,start_time,input,output"
    def quote(path):return "'"+str(path).replace("'","''")+"'"
    def to_file(tag,query):
        p=dir/(tag+".parquet")
        clock=time.perf_counter_ns()
        c.execute(f"COPY ({query}) TO {quote(p)} (FORMAT PARQUET, COMPRESSION zstd, ROW_GROUP_SIZE 2048)")
        ns=time.perf_counter_ns()-clock
        b=p.read_bytes();assert b[:4]==b[-4:]==b"PAR1"
        return (p,len(b),hashlib.sha256(b).hexdigest(),ns)
    def balanced(tag,table):
        n=c.execute(f"select count(*) from {table}").fetchone()[0]
        return [to_file(f"{tag}-{k}",f"SELECT {fields} FROM {table} ORDER BY trace_id,start_time LIMIT {n*(k+1)//4-n*k//4} OFFSET {n*k//4}") for k in range(4)]
    def shard(tag,table,buckets,old=None):
        out=[];over={i for i in buckets}
        for k in range(4):
            if k in over:out.append(to_file(f"{tag}-{k}",f"SELECT {fields} FROM {table} WHERE bucket={k} ORDER BY trace_id,start_time"))
            else:out.append(old[k])
        return out
    base_balanced=balanced("base", "base")
    base_fixed=shard("fixed", "base", range(4))
    for shape in ("localized","spread"):
        where="WHERE bucket=0" if shape=="localized" else ""
        take="where r<=8" if shape=="localized" else "where r<=2"
        c.execute(f"""
        CREATE OR REPLACE TABLE late AS
        WITH population AS (
            SELECT DISTINCT trace_id,bucket FROM base {where}
        ), ranked AS (
            SELECT *,row_number() OVER(PARTITION BY bucket ORDER BY trace_id) r FROM population
        ), chosen AS (SELECT * FROM ranked {take})
        SELECT trace_id,sha256('late/'||trace_id||'/'||j)[:16] span_id,
               timestamp '2026-12-01' + (j*317+bucket) * interval 1 second start_time,
               repeat(sha256('late input/'||trace_id||'/'||j),8) input,
               repeat(sha256('late output/'||trace_id||'/'||j),6) output,
               bucket
        FROM chosen,range(8) r(j)
        """)
        c.execute("CREATE OR REPLACE VIEW all_spans AS SELECT * FROM base UNION ALL SELECT * FROM late")
        touched=[x[0] for x in c.execute("SELECT DISTINCT bucket FROM late ORDER BY bucket").fetchall()]
        assert len(touched)==(1 if shape=="localized" else 4)
        truth=c.execute(f"SELECT {fields} FROM all_spans ORDER BY trace_id,span_id").fetchall()
        assert len(truth)==14064
        variants={
           "append-tail":(base_balanced,[*base_balanced,to_file(f"{shape}-tail",f"SELECT {fields} FROM late ORDER BY trace_id,start_time")]),
           "rank-recluster":(base_balanced,balanced(shape+"-balanced","all_spans")),
           "fixed-prefix":(base_fixed,shard(shape+"-fixed","all_spans",touched,base_fixed)),
        }
        for label,(old,new) in variants.items():
            src="["+(",".join(quote(x[0]) for x in new))+"]"
            got=c.execute(f"SELECT {fields} FROM read_parquet({src}) ORDER BY trace_id,span_id").fetchall()
            assert got==truth
            prior={x[2] for x in old}
            fresh=[x for x in new if x[2] not in prior]
            print(json.dumps(dict(shape=shape,layout=label,rows=len(got),touched=touched,
                exact_output=True,base_bytes=sum(x[1] for x in old),snapshot_bytes=sum(x[1] for x in new),
                additional_whole_parquet_bytes=sum(x[1] for x in fresh),new_files=len(fresh),
                encode_ns=sum(x[3] for x in fresh),paths=len(new))))
    c.close()

if __name__=="__main__":
    with tempfile.TemporaryDirectory(prefix="spur-late-lr1066-") as p:main(Path(p))
