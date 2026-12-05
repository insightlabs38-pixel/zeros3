from pathlib import Path
import resource,subprocess,sys,time
t=time.monotonic()
p=subprocess.run(["taskset","-c","8",sys.argv[1],"-test.v","-test.run","^TestMA82IsolatedReplay$"])
print("seconds=%.3f peak_kib=%d"%(time.monotonic()-t,resource.getrusage(resource.RUSAGE_CHILDREN).ru_maxrss))
sys.exit(p.returncode)
