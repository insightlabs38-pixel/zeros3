import os, sys, time
log, lane, run, *command = sys.argv[1:]
start = time.monotonic()
pid = os.posix_spawnp(command[0], command, os.environ)
_, status, r = os.wait4(pid, 0)
with open(log, "a", encoding="utf-8") as f:
 print(lane, run, f"{time.monotonic()-start:.6f}", f"{r.ru_utime:.6f}", f"{r.ru_stime:.6f}", r.ru_maxrss, r.ru_oublock, sep="\t", file=f)
sys.exit(os.waitstatus_to_exitcode(status))
