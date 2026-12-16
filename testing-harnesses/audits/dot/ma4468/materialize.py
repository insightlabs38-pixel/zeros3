"""Genuine high-cardinality Bloom metadata gaps under the same pinned DuckDB."""
import json,sys,tempfile
from pathlib import Path
here=Path(__file__).resolve().parent
sys.path.insert(0,str(here.parent/"lr1012"))
from trace import unpack

def main(d):
    with tempfile.TemporaryDirectory(prefix="ducks-bloom-wide-") as x:
        unpack(Path(x),json.loads((here.parent/"lr1018/reader.json").read_text()))
        import duckdb
        assert duckdb.__version__=="2.0.1"
        c=duckdb.connect();c.execute("SET threads=1")
        fields=["sha256('trace/'||i%16384)[:32] trace_id","i span_number"]
        for j in range(18):
            card=2048 if j%3 else 16384
            fields.append(f"sha256('f{j}/'||(i*{j*2+1})%{card})[:24] tag_{j}")
        c.execute("CREATE TABLE telemetry AS SELECT "+",".join(fields)+" FROM range(40000) x(i)")
        for order,suffix in (("span_number","dispersed"),("trace_id,span_number","clustered")):
            p=d/f"wide-{suffix}.parquet"
            c.execute(f"COPY (SELECT * FROM telemetry ORDER BY {order}) TO '{p}' (FORMAT PARQUET, COMPRESSION zstd, ROW_GROUP_SIZE 32768, DICTIONARY_SIZE_LIMIT 32768, WRITE_BLOOM_FILTER true)")
            n,big,total=c.execute("SELECT count(bloom_filter_offset),max(bloom_filter_length),sum(bloom_filter_length) FROM parquet_metadata(?)",[str(p)]).fetchone()
            assert n>=18 and total>=16384
            print(json.dumps(dict(ref=order,filters=n,max_bytes=big,sum_bytes=total,encoded_bytes=p.stat().st_size)))
        c.close()
if __name__=="__main__":
    d=Path(sys.argv[1]);d.mkdir(exist_ok=True);main(d)
