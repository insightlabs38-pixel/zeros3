#!/usr/bin/env python3
"""Bounded local Go build-cache reclamation; never touches studies or source."""
import os,time
from pathlib import Path
cache=Path('/tmp/zs-resume/cache')
LIMIT=400*1024*1024
GO_ARCHIVE_MIN=30*1024*1024
for _ in range(240): # at most two hours; no network or artificial runner activity
    if not cache.is_dir():break
    f=os.statvfs(cache)
    avail=f.f_bavail*f.f_frsize
    if avail<LIMIT:
        reclaimed=0
        for p in cache.glob('*/*'):
            try:
                st=p.stat()
                if st.st_size>GO_ARCHIVE_MIN and time.time()-st.st_mtime>120:
                    with p.open('rb') as fd:magic=fd.read(8)
                    if magic==b'!<arch>\n':
                        p.unlink()
                        reclaimed+=st.st_size
            except FileNotFoundError:pass
        if reclaimed:print(time.strftime('%Y-%m-%dT%H:%M:%SZ',time.gmtime()),'reclaimed_bytes',reclaimed,flush=True)
    time.sleep(30)
