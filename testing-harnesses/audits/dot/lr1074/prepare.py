from pathlib import Path
import sys
old,dst=map(Path,sys.argv[1:]);s=old.read_text()
s=s.replace('DICTIONARY_SIZE_LIMIT 8192','DICTIONARY_SIZE_LIMIT 512')
s=s.replace('for i in (17,173,-1):','for i in (17,*range(800,816)):')
old='tid=writers.execute("select sha256(\'trace/\'||?)[:32]",[i]).fetchone()[0] if i>=0 else "0"*32'
assert s.count(old)==1
s=s.replace(old,'''tid=writers.execute("select sha256('trace/'||?)[:32]",[i]).fetchone()[0] if i==17 else "7"+hashlib.sha256(f"missing/{i}".encode()).hexdigest()[:31]''')
a='''for variant,columnsQ in (("full",columns),("projected","input,output,span_id,name,type,start_time")):'''
assert s.count(a)==1
s=s.replace(a,'''for variant,columnsQ in (("full",columns),):''')
s=s.replace('print(json.dumps(dict(day=day,query=variant,id=i,**row)))','''assert row["rows"]== (89 if i==17 else 0)
                    print(json.dumps(dict(day=day,query=variant,id=i,**row)))''')
start=s.index('\n        for row in measure("type,count')
stop=s.index('\n    writers.close()',start)
s=s[:start]+s[stop:]
i=s.index('\n    class Tape')
s=s[:i]+'''
    # Make sure at least the intended arrival-order groups actually span
    # the interior negative probe. A boundary miss would be trivially
    # skipped by ordinary min/max and would not test Bloom pruning.
    tested=0
    interior="7"+hashlib.sha256(b"missing/800").hexdigest()[:31]
    for name in files:
        if not name.startswith("arrival-nobloom-"):continue
        n=writers.execute("SELECT count(*) FROM parquet_metadata(?) WHERE path_in_schema='trace_id' AND stats_min_value<=? AND stats_max_value>=?",[str(root/name),interior,interior]).fetchone()[0]
        tested+=n
    if tested<8:raise AssertionError(("not an interior row-group miss",tested))
'''+s[i:]
s=s.replace('prefix="spurtrace-lr1070-"','prefix="spurtrace-lr1074-"')
dst.write_text(s)
