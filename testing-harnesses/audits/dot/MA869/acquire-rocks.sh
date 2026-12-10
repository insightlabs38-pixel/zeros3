#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
name=rocksdict-0.3.28-cp312-cp312-manylinux_2_28_x86_64.whl
expected=626e782120abab55ec765eb46afd1924eaff573db02b32cfdf5deb4a64260263
curl --proto '=https' -fsSL --retry 2 --connect-timeout 8 --max-time 40 https://pypi.org/pypi/rocksdict/0.3.28/json -o ma869/tmp/rocksdict.json
url=$(python - "$name" "$expected" <<'PY'
from pathlib import Path
import json,sys
d=json.loads(Path("ma869/tmp/rocksdict.json").read_text())
rows=[x for x in d["urls"] if x["filename"]==sys.argv[1]]
assert len(rows)==1 and rows[0]["digests"]["sha256"]==sys.argv[2]
url=rows[0]["url"];assert url.startswith("https://files.pythonhosted.org/")
print(url)
PY
)
printf '%s  %s\n' "$expected" "$url" >ma869/raw/wheel.txt
curl --proto '=https' -fsSL --retry 2 --connect-timeout 8 --max-time 60 "$url" -o "ma869/tmp/$name"
printf '%s  %s\n' "$expected" "ma869/tmp/$name"|sha256sum -c -
python -m zipfile -e "ma869/tmp/$name" ma869/tmp/rocks-fixture-tool
