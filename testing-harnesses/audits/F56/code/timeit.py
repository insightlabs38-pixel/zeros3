#!/usr/bin/env python3
"""timeit.py LABEL CMD...: run CMD (stdout passed through), then print to stderr LABEL wall, child CPU and peak RSS."""
import resource, subprocess, sys, time
t = time.time()
rc = subprocess.call(sys.argv[2:])
ru = resource.getrusage(resource.RUSAGE_CHILDREN)
print("%s rc %d wall %.2f s cpu %.2f s maxrss %d KB" % (sys.argv[1], rc, time.time() - t, ru.ru_utime + ru.ru_stime, ru.ru_maxrss), file=sys.stderr)
sys.exit(rc)
