#!/usr/bin/env python3
"""ru.py OUT -- cmd...: run cmd with stdout+stderr to OUT, append an F25RU line (wall, user, sys, maxrss KiB, exit)."""
import os, sys, time, subprocess
out = sys.argv[1]; cmd = sys.argv[3:]
with open(out, "w") as f:
    t0 = time.time(); p = subprocess.Popen(cmd, stdout=f, stderr=subprocess.STDOUT)
    _, st, ru = os.wait4(p.pid, 0); wall = time.time() - t0
    f.write(f"F25RU\twall={wall:.3f}\tuser={ru.ru_utime:.3f}\tsys={ru.ru_stime:.3f}\tmaxrss_kib={ru.ru_maxrss}\texit={os.waitstatus_to_exitcode(st)}\n")
sys.exit(0)
