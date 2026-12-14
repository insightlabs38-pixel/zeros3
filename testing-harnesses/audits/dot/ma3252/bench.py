"""Real CLI per-process CPU/wall/RSS with explicit duplicate-stock arms."""
import hashlib
import json
import os
from pathlib import Path
import tempfile
import time
import sys

stock,candidate,*fixtures=sys.argv[1:]
scope_table={
 "global":[],
 "bucket":["-bucket","b"],
 "prefix":["-bucket","b","-prefix","p/"],
 "absent":["-bucket","missing","-key","none"],
}
def call(binary,args):
    with tempfile.TemporaryFile() as out,tempfile.TemporaryFile() as err:
        dup=lambda old,new:(os.POSIX_SPAWN_DUP2,old,new)
        start=time.monotonic_ns()
        pid=os.posix_spawn(binary,[binary,*args],dict(os.environ,GOMAXPROCS="2"),
            file_actions=[dup(out.fileno(),1),dup(err.fileno(),2)])
        _,code,usage=os.wait4(pid,0)
        elapsed=time.monotonic_ns()-start
        out.seek(0);err.seek(0)
        body,errors=out.read(),err.read()
        assert code==0 and not errors,(code,errors)
        return body,dict(elapsed_ns=elapsed,user_ns=round(usage.ru_utime*1e9),
                         system_ns=round(usage.ru_stime*1e9),rss_kib=usage.ru_maxrss)
for fixture in fixtures:
    rows=int(Path(fixture).name.split("-")[1])
    for scope,args in scope_table.items():
        cmd=["stats","-store",fixture,"-json",*args]
        want, _=call(stock,cmd)
        assert call(candidate,cmd)[0]==want
        stock_obj=json.loads(want)
        if scope=="global":
            assert stock_obj["current_object_count"]==rows+1
        for trial in range(9):
            for i in range(3):
                arm=(i+trial)%3
                got,metrics=call(candidate if arm==1 else stock,cmd)
                assert got==want
                print(json.dumps(dict(rows=rows,scope=scope,trial=trial,arm=arm,
                    sha256=hashlib.sha256(got).hexdigest(),**metrics),sort_keys=True),flush=True)
