# meas.py OUT -- CMD...: run CMD, write "maxrss_kb wall_s cpu_s rc" of the child to OUT.
import resource, subprocess, sys, time
out = sys.argv[1]; cmd = sys.argv[sys.argv.index("--") + 1:]
t = time.time(); rc = subprocess.call(cmd, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL); wall = time.time() - t
ru = resource.getrusage(resource.RUSAGE_CHILDREN)
open(out, "w").write(f"{ru.ru_maxrss} {wall:.3f} {ru.ru_utime + ru.ru_stime:.3f} {rc}\n")
