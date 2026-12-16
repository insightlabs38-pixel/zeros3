#!/usr/bin/env python3
from pathlib import Path
import json, sys, tempfile
here=Path(__file__).resolve().parent
sys.path.insert(0,str(here.parent/'lr1012'))
from trace import unpack
a,b=map(str,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix='duck-multigap') as m:
    unpack(Path(m),json.loads((here.parent/'lr1018'/'reader.json').read_text()))
    import duckdb
    assert duckdb.__version__=='2.0.1'
    c=duckdb.connect()
    qry=[
        ("SELECT count(*), sum(span_number), sum(length(trace_id)), sum(CAST(hash(trace_id, tag_4, tag_12, tag_17) AS HUGEINT)) FROM read_parquet(?)",[]),
        ("SELECT span_number,tag_1,tag_17 FROM read_parquet(?) WHERE trace_id=sha256('trace/'||?)[:32] ORDER BY 1",[66]),
        ("SELECT count(*) FROM read_parquet(?) WHERE tag_4=sha256('f4/'||?)[:24]",[1597]),
        ("SELECT count(*) FROM read_parquet(?) WHERE trace_id=sha256('trace/'||?)[:32]",[919823]),
    ]
    out=[]
    for sql,x in qry:
        y,z=[c.execute(sql,[f,*x]).fetchall() for f in (a,b)]
        assert y==z,(sql,y,z)
        out.append(y)
    print(json.dumps(dict(duckdb=duckdb.__version__,queries=len(qry),results=out)))
