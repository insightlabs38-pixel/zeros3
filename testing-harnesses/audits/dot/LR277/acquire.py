#!/usr/bin/env python3
"""Extract only pinned public Microsoft net8 assemblies as non-executed fixtures."""
import hashlib, pathlib, sys, urllib.request, zipfile
out=pathlib.Path(sys.argv[1])
out.mkdir(parents=True,exist_ok=True)
for pkg,ver,member in [
 ("system.text.json","8.0.5","System.Text.Json.dll"),
 ("microsoft.extensions.dependencyinjection","8.0.1","Microsoft.Extensions.DependencyInjection.dll"),
]:
 norm=f"{pkg}.{ver}.nupkg"
 url=f"https://api.nuget.org/v3-flatcontainer/{pkg}/{ver}/{norm}"
 p=out/norm
 if not p.is_file():
  with urllib.request.urlopen(url,timeout=30) as r: b=r.read(12_000_001)
  if len(b)>12_000_000:raise ValueError("bundle limit")
  p.write_bytes(b)
 with zipfile.ZipFile(p) as z:
  n=f"lib/net8.0/{member}"
  assert 1024<z.getinfo(n).file_size<8_000_000
  b=z.read(n)
 assert b[:2]==b"MZ"
 (out/member).write_bytes(b)
 print(url,n,hashlib.sha256(p.read_bytes()).hexdigest(),len(b),hashlib.sha256(b).hexdigest(),sep="\t")
