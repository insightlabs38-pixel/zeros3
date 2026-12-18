"""Generate a canonical deeper inventory panel; never reads real backup data."""
import hashlib,sys
from pathlib import Path
p=Path(sys.argv[1]); tmp=p.with_suffix(".partial")
if p.exists(): raise SystemExit(0)
with tmp.open("w",encoding="ascii",newline="\n") as f:
    f.write("zeros3-backup-inventory 1\n")
    for i in range(65536):
        h=hashlib.sha256(("retained-backup-holdout/"+str(i)).encode()).hexdigest()
        f.write(f"{h} {i*17} image/tier/warm/objects/{i>>12:02x}/{i>>8:04x}/{i>>4:05x}/{i:064x}.record\n")
tmp.replace(p)
