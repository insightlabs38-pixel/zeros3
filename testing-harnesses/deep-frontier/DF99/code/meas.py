# meas.py OUT -- CMD...: run CMD (stdout to OUT.out), write its wall time, CPU, peak RSS and exit code as JSON to OUT.
import json, resource, subprocess, sys, time
out = sys.argv[1]; cmd = sys.argv[sys.argv.index("--") + 1:]
t = time.time()
with open(out + ".out", "w") as so:
    rc = subprocess.call(cmd, stdout=so, stderr=subprocess.STDOUT)
wall = time.time() - t
ru = resource.getrusage(resource.RUSAGE_CHILDREN)
json.dump({"wall_s": round(wall, 3), "client_cpu_s": round(ru.ru_utime + ru.ru_stime, 3), "client_rss_kb": ru.ru_maxrss, "rc": rc}, open(out, "w"))
