"""Reacquire pinned NuGet archive members as inert bytes. Never load assemblies."""
import hashlib
import json
from pathlib import Path
import subprocess
import zipfile

d=Path(__file__).resolve().parent
data=d/"data"
data.mkdir(exist_ok=True)
for row in json.loads((d/"manifest.json").read_text()):
    pkg,ver=row["id"],row["version"]
    raw=data/(pkg+".dll")
    def valid(path,n,h):
        return path.exists() and path.stat().st_size==n and hashlib.sha256(path.read_bytes()).hexdigest()==h
    if valid(raw,row["bytes"],row["sha256"]):
        continue
    p=data/(pkg+".nupkg")
    if not valid(p,row["archive_bytes"],row["archive_sha256"]):
        uri=f"https://api.nuget.org/v3-flatcontainer/{pkg}/{ver}/{pkg}.{ver}.nupkg"
        tmp=p.with_suffix(".tmp")
        subprocess.run(["curl","-fsSL","--max-time","30","--max-filesize",
                        str(row["archive_bytes"]),uri,"-o",str(tmp)],check=True)
        assert valid(tmp,row["archive_bytes"],row["archive_sha256"])
        tmp.replace(p)
    with zipfile.ZipFile(p) as z:
        entry=z.getinfo(row["member"])
        assert entry.file_size==row["bytes"]
        payload=z.read(entry)
        assert hashlib.sha256(payload).hexdigest()==row["sha256"]
        raw.write_bytes(payload)
