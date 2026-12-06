"""Reacquire exactly the released CLR inputs of LR67; never executes them."""
import argparse
import csv
import hashlib
import io
from pathlib import Path
import urllib.request
import zipfile

p = argparse.ArgumentParser(description=__doc__)
p.add_argument("original_receipts", type=Path)
p.add_argument("extra_receipts", type=Path)
p.add_argument("out", type=Path)
a = p.parse_args()

def digest(x):
    return hashlib.sha256(x).hexdigest()

def read_tsv(path):
    with path.open(newline="") as handle:
        return list(csv.DictReader(handle, delimiter="\t"))

newt = "newtonsoft.json"
immut = "system.collections.immutable"
original = read_tsv(a.original_receipts)
old = next(x for x in original if x["package"] == newt and x["version"] == "13.0.3")
refs = [(x, Path(x["member"]).stem + "-" + x["version"] + ".dll") for x in original]
refs.append((old, newt+"-Newtonsoft.Json.dll"))
refs.append(({
    "url": ("https://api.nuget.org/v3-flatcontainer/system.collections.immutable/"
            "8.0.0/system.collections.immutable.8.0.0.nupkg"),
    "member": "lib/netstandard2.0/System.Collections.Immutable.dll",
    "bytes": "252680",
    "member_sha256": "5b1b1c83ba3d135c2fdfe425842fbe9c7432878b7e468623acb554c69b4c130f",
}, immut+"-System.Collections.Immutable.dll"))
for (group, desc) in (
    ("original", refs),
    ("holdout", [(dict(url=x["url"], member=x["entry"], bytes=x["dll_B"],
                       member_sha256=x["dll_sha256"], package_sha256=x["archive_sha256"]),
                  x["file"]) for x in read_tsv(a.extra_receipts)]),
):
    out = a.out/group
    out.mkdir(parents=True, exist_ok=True)
    for x, name in desc:
        dest = out/name
        if dest.is_file():
            blob = dest.read_bytes()
        else:
            with urllib.request.urlopen(x["url"], timeout=35) as response:
                package = response.read(32 << 20)
            if x.get("package_sha256") and digest(package) != x["package_sha256"]:
                raise ValueError(f"archive receipt did not match: {name}")
            with zipfile.ZipFile(io.BytesIO(package)) as archive:
                blob = archive.read(x["member"])
        if len(blob) != int(x["bytes"]) or digest(blob) != x["member_sha256"]:
            raise ValueError(f"extracted bytes did not match: {name}")
        if not dest.is_file():
            dest.write_bytes(blob)
        print(group, name, len(blob), digest(blob), sep="\t")
