import resource,subprocess,sys,time
at=time.monotonic()
p=subprocess.run(sys.argv[1:])
print("process_wall_seconds",time.monotonic()-at)
print("process_maxrss_KiB",resource.getrusage(resource.RUSAGE_CHILDREN).ru_maxrss)
raise SystemExit(p.returncode)
