import resource, subprocess, sys, time
if len(sys.argv) < 2:
    raise SystemExit("need child argv")
start = time.monotonic()
proc = subprocess.run(sys.argv[1:], check=False)
usage = resource.getrusage(resource.RUSAGE_CHILDREN)
print(f'wall={time.monotonic()-start:.4f} user={usage.ru_utime:.4f} sys={usage.ru_stime:.4f} maxrss_kib={usage.ru_maxrss}')
raise SystemExit(proc.returncode)
