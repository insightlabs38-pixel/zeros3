import resource,subprocess,sys,time
start=time.monotonic()
p=subprocess.run(sys.argv[1:])
r=resource.getrusage(resource.RUSAGE_CHILDREN)
print(f"host-child-maxrss-kib={r.ru_maxrss} elapsed-seconds={time.monotonic()-start:.4f} user={r.ru_utime:.4f} system={r.ru_stime:.4f}")
sys.exit(p.returncode)
