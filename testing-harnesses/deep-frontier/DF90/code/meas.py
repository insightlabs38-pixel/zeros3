# meas.py LABEL -- CMD...: run CMD; print one JSON line with the child's wall, user+sys CPU, max RSS,
# block I/O (512 B units) and context switches; stdout of CMD is kept in "out" (first 2000 chars).
import json, resource, subprocess, sys, time
label = sys.argv[1]; cmd = sys.argv[sys.argv.index("--") + 1:]
t = time.time(); p = subprocess.run(cmd, capture_output=True, text=True); wall = time.time() - t
ru = resource.getrusage(resource.RUSAGE_CHILDREN)
print(json.dumps({"label": label, "rc": p.returncode, "wall_s": round(wall, 3), "cpu_s": round(ru.ru_utime + ru.ru_stime, 3),
    "user_s": round(ru.ru_utime, 3), "sys_s": round(ru.ru_stime, 3), "maxrss_mb": round(ru.ru_maxrss / 1024, 1),
    "inblk": ru.ru_inblock, "outblk": ru.ru_oublock, "vcsw": ru.ru_nvcsw, "ivcsw": ru.ru_nivcsw,
    "err": p.stderr[-500:] if p.returncode else ""}), flush=True)
