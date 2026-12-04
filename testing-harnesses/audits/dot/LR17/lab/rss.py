#!/usr/bin/env python3
import resource
import subprocess
import sys
import time
from pathlib import Path
summary,stdout,*args=sys.argv[1:]
begin=time.monotonic_ns()
with Path(stdout).open('w') as out:
 result=subprocess.run(args,stdout=out,stderr=subprocess.STDOUT,check=False)
ru=resource.getrusage(resource.RUSAGE_CHILDREN)
Path(summary).write_text(f'peak_rss_KiB\twall_ms\texit\n{ru.ru_maxrss}\t{(time.monotonic_ns()-begin)/1e6:.3f}\t{result.returncode}\n')
raise SystemExit(result.returncode)
