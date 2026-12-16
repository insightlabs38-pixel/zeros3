#!/usr/bin/env python3
"""rtime.py CMD...: run CMD, then print to stderr wall, user, sys and peak RSS (wait4 rusage) as F45RSS."""
import os, sys, time
t0 = time.time(); pid = os.fork()
if pid == 0:
    os.execvp(sys.argv[1], sys.argv[1:])
_, st, ru = os.wait4(pid, 0)
print("F45RSS maxrss_kb=%d wall=%.2f user=%.2f sys=%.2f" % (ru.ru_maxrss, time.time() - t0, ru.ru_utime, ru.ru_stime), file=sys.stderr)
sys.exit(os.waitstatus_to_exitcode(st))
