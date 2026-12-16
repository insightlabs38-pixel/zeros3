from pathlib import Path
import sys
src,out=map(Path,sys.argv[1:]);s=src.read_text()
s=s.replace('layouts=("arrival","within-file","cluster-day")','layouts=("arrival-nobloom","arrival-bloom","cluster-nobloom","cluster-bloom")')
s=s.replace('total={}','total={}\n    filters={}\n    trace_filters={}')
s=s.replace('total[layout]=0','total[layout]=0\n        filters[layout]=0\n        trace_filters[layout]=0')
s=s.replace('if layout=="cluster-day" else "start_time"','if layout.startswith("cluster") else "start_time"')
a='writers.execute(f"COPY ({seq}) TO \'{p}\' (FORMAT PARQUET, COMPRESSION ZSTD, ROW_GROUP_SIZE 2048)")'
assert s.count(a)==1
s=s.replace(a,'''enabled="true" if layout.endswith("-bloom") else "false"
                writers.execute(f"COPY ({seq}) TO '{p}' (FORMAT PARQUET, COMPRESSION ZSTD, ROW_GROUP_SIZE 2048, DICTIONARY_SIZE_LIMIT 8192, WRITE_BLOOM_FILTER {enabled}, BLOOM_FILTER_FALSE_POSITIVE_RATIO 0.01)")
                allf,tracef=writers.execute("SELECT COALESCE(sum(bloom_filter_length),0),COALESCE(sum(bloom_filter_length) FILTER (WHERE path_in_schema='trace_id'),0) FROM parquet_metadata(?)",[str(p)]).fetchone()
                filters[layout]+=allf;trace_filters[layout]+=tracef
                if enabled=="false":assert allf==tracef==0,(layout,allf,tracef)
                else:assert tracef>0,(layout,allf,tracef)''')
s=s.replace('encoded_bytes=total[layout],','encoded_bytes=total[layout], bloom_bytes=filters[layout], trace_bloom_bytes=trace_filters[layout],')
s=s.replace('for i in (17,173):','for i in (17,173,-1):').replace('tid=writers.execute("select sha256(\'trace/\'||?)[:32]",[i]).fetchone()[0]','tid=writers.execute("select sha256(\'trace/\'||?)[:32]",[i]).fetchone()[0] if i>=0 else "0"*32')
s=s.replace('suffix="spurtrace-lr1064-"','suffix="spurtrace-lr1070-"').replace('prefix="spurtrace-lr1064-"','prefix="spurtrace-lr1070-"')
out.write_text(s)
