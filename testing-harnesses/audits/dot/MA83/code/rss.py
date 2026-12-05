import resource, subprocess, sys, time
s=time.monotonic()
p=subprocess.run(["taskset","-c","0,1",sys.argv[1],"-test.v","-test.run","^TestMA83Isolated$"])
print("seconds=%.3f peak_kib=%d"%(time.monotonic()-s,resource.getrusage(resource.RUSAGE_CHILDREN).ru_maxrss))
sys.exit(p.returncode)
