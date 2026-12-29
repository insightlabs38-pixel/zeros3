"""Fetch the pinned DLL as inert bytes; no loader or runtime is invoked."""
import hashlib
from pathlib import Path
import subprocess
import zipfile

d=Path(__file__).resolve().parent/"data"
d.mkdir(exist_ok=True)
target=d/"roslyn-4.13.0.dll"
sha="f821a111a5bb6404a1000884bd52bcf911a47f3449ae3a793bdc8f632451f04d"
def sha256(b):
    return hashlib.sha256(b).hexdigest()
if not target.exists() or sha256(target.read_bytes())!=sha:
    p=d/"roslyn-4.13.0.nupkg"
    artifact="8f33bbff68fbacfaaee17b66e25861d888da8b0f9a524891fb2627f9af2683f3"
    if not p.exists() or sha256(p.read_bytes())!=artifact:
        subprocess.run(["curl","-fsSL","--max-time","24","--max-filesize","18000000",
            "-o",str(p),"https://api.nuget.org/v3-flatcontainer/microsoft.codeanalysis.csharp/4.13.0/microsoft.codeanalysis.csharp.4.13.0.nupkg"],check=True)
    assert p.stat().st_size==17105292 and sha256(p.read_bytes())==artifact
    with zipfile.ZipFile(p) as z:
        info=z.getinfo("lib/netstandard2.0/Microsoft.CodeAnalysis.CSharp.dll")
        assert info.file_size==7074088
        raw=z.read(info)
        assert sha256(raw)==sha
        target.write_bytes(raw)
print(sha)
