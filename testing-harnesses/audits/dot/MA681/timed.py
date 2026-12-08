import resource
import subprocess
import sys
import time
from pathlib import Path

tim,output,log,*argv=sys.argv[1:]
t=time.perf_counter()
with open(output,"xb") as out,open(log,"xb") as err:
    child=subprocess.run(argv,stdout=out,stderr=err,check=False)
elapsed=time.perf_counter()-t
cpu=resource.getrusage(resource.RUSAGE_CHILDREN)
Path(tim).write_text(f"{elapsed:.6f} {cpu.ru_utime:.6f} {cpu.ru_stime:.6f} {cpu.ru_maxrss}\n")
sys.exit(child.returncode)
