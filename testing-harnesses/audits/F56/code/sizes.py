#!/usr/bin/env python3
"""sizes.py STORE...: allocated bytes of each store, every inode once, without the disposable plan cache (plan-cache/)."""
import os, sys
for st in sys.argv[1:]:
    seen, tot, pc = set(), 0, 0
    for root, dirs, files in os.walk(st):
        for n in dirs + files:
            p = os.path.join(root, n)
            s = os.lstat(p)
            if s.st_ino in seen:
                continue
            seen.add(s.st_ino)
            b = s.st_blocks * 512
            if os.path.relpath(p, st).split(os.sep)[0] == "plan-cache":
                pc += b
            else:
                tot += b
    print("%-40s %12d alloc_without_plan_cache %10d plan_cache" % (os.path.basename(st), tot, pc))
