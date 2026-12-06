"""Pinned public NuGet inputs for the LR70 confirmation; never execute packages."""
import csv
import hashlib
from io import BytesIO
from pathlib import Path
import sys
import urllib.request
from zipfile import ZipFile

def sha(b): return hashlib.sha256(b).hexdigest()

out = Path(sys.argv[1])
out.mkdir(parents=True, exist_ok=True)
w = csv.writer(sys.stdout, delimiter="\t", lineterminator="\n")
w.writerow(("family", "version", "url", "member", "file", "nupkg_bytes", "nupkg_sha256", "dll_bytes", "dll_sha256"))
for name, versions in (
    ("Google.Protobuf", ("3.25.3","3.27.3","3.29.3")),
    ("YamlDotNet", ("15.1.2","16.0.0","16.3.0")),
    ("Mono.Cecil", ("0.11.4","0.11.5","0.11.6")),
):
    for ver in versions:
        x = name.lower()
        url = f"https://api.nuget.org/v3-flatcontainer/{x}/{ver}/{x}.{ver}.nupkg"
        member = f"lib/netstandard2.0/{name}.dll"
        with urllib.request.urlopen(url, timeout=30) as response:
            b = response.read((16 << 20) + 1)
        if len(b) > 16 << 20:
            raise ValueError("package too large")
        with ZipFile(BytesIO(b)) as z:
            e = z.getinfo(member)
            if e.file_size > 8 << 20:
                raise ValueError("member too large")
            dll = z.read(e)
        if not dll.startswith(b"MZ"):
            raise ValueError("not a PE artifact")
        namever = f"{name}-{ver}.dll"
        (out/namever).write_bytes(dll)
        w.writerow((name,ver,url,member,namever,len(b),sha(b),len(dll),sha(dll)))
        sys.stdout.flush()
