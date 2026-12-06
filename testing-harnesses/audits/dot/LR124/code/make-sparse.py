#!/usr/bin/env python3
from pathlib import Path
import shutil,sys
out,compiler,release=map(Path,sys.argv[1:4])
with out.open('wb') as f:
 f.truncate(96<<20)
 for off,src in [(4<<20,compiler),(64<<20,release)]:
  f.seek(off)
  with src.open('rb') as h:shutil.copyfileobj(h,f)
