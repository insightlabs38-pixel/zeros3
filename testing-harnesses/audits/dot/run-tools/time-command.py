import resource, subprocess, sys, time
start=time.perf_counter()
rc=subprocess.call(sys.argv[1:])
print(f"compile_seconds={time.perf_counter()-start:.3f} max_rss_kib={resource.getrusage(resource.RUSAGE_CHILDREN).ru_maxrss}",flush=True)
sys.exit(rc)
