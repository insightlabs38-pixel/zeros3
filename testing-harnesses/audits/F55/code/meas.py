#!/usr/bin/env python3
"""Measurement helpers: run a command and report wall, CPU (user+sys of it and its waited-for children, wait4
rusage), peak RSS, and the device bytes written (vda sectors from /proc/diskstats, after a sync before and after)."""
import json, os, subprocess, sys, tempfile, time

def disk_written(dev='vda'):
    for l in open('/proc/diskstats'):
        f = l.split()
        if f[2] == dev:
            return int(f[9]) * 512
    return 0

def du(path):
    """allocated bytes (st_blocks) of a tree"""
    t = 0
    for root, dirs, files in os.walk(path):
        for n in files:
            try: t += os.lstat(os.path.join(root, n)).st_blocks * 512
            except FileNotFoundError: pass
    return t

def timed(cmd, stdin=None, stdout=None, env=None, cwd=None):
    os.sync(); w0 = disk_written()
    with tempfile.TemporaryFile() as eo, tempfile.TemporaryFile() as oo:
        t0 = time.perf_counter()
        p = subprocess.Popen(cmd, stdin=stdin, stdout=stdout if stdout is not None else oo, stderr=eo, env=env, cwd=cwd)
        _, status, ru = os.wait4(p.pid, 0)
        wall = time.perf_counter() - t0
        p.returncode = os.waitstatus_to_exitcode(status)
        eo.seek(0); oo.seek(0)
        err, out = eo.read().decode(errors='replace'), oo.read().decode(errors='replace')
    os.sync(); w1 = disk_written()
    return dict(rc=p.returncode, wall=round(wall, 3), cpu=round(ru.ru_utime + ru.ru_stime, 3), rss_mb=round(ru.ru_maxrss / 1024, 1),
                written=w1 - w0, out=out[-4000:], err=err[-2000:])

if __name__ == '__main__':
    r = timed(sys.argv[1:]); r.pop('out'); print(json.dumps(r))
