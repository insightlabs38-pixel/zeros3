#!/usr/bin/env python3
"""meas.py OUT -- CMD...: run CMD (stdout to OUT.out, stderr to OUT.err) and write a receipt
{wall_s,user_s,sys_s,maxrss_kb,read_blk,write_blk,rc} to OUT. read_blk/write_blk are
rusage ru_inblock/ru_oublock (512-byte units, Linux task I/O accounting: bytes the process
caused to be read from / written to the block layer, page-cache dirtying included)."""
import json, resource, subprocess, sys, time
out = sys.argv[1]; cmd = sys.argv[sys.argv.index("--") + 1:]
t = time.monotonic()
with open(out + ".out", "wb") as f, open(out + ".err", "wb") as e:
    rc = subprocess.call(cmd, stdout=f, stderr=e)
wall = time.monotonic() - t
ru = resource.getrusage(resource.RUSAGE_CHILDREN)
json.dump({"wall_s": round(wall, 4), "user_s": ru.ru_utime, "sys_s": ru.ru_stime, "maxrss_kb": ru.ru_maxrss,
           "read_bytes": ru.ru_inblock * 512, "write_bytes": ru.ru_oublock * 512, "rc": rc}, open(out, "w"))
sys.exit(rc)
