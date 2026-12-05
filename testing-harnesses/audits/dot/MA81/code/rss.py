#!/usr/bin/env python3
import resource,subprocess,sys,time
exe=sys.argv[1]
start=time.monotonic()
p=subprocess.run(["taskset","-c","8",exe,"-test.v","-test.run","^TestMA81ParallelExactness$"])
print("elapsed=%.3f s max_rss=%d KiB"%(time.monotonic()-start,resource.getrusage(resource.RUSAGE_CHILDREN).ru_maxrss))
sys.exit(p.returncode)
