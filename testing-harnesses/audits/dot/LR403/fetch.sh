#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p fixtures raw
root=https://huggingface.co/EleutherAI/pythia-14m
for step in 1000 2000 100000 101000;do
 curl -fLsS --connect-timeout 8 --max-time 25 "https://huggingface.co/api/models/EleutherAI/pythia-14m/revision/step$step" >"raw/rev-$step.json.tmp"
 pin=$(python3 -c 'import json,sys;x=json.load(open(sys.argv[1]));assert any(k["rfilename"]=="model.safetensors" for k in x["siblings"]);print(x["sha"])' "raw/rev-$step.json.tmp")
 [[ "$pin" =~ ^[0-9a-f]{40}$ ]]
 mv "raw/rev-$step.json.tmp" "raw/rev-$step.json"
 target="fixtures/step$step.safetensors"
 if ! [ -s "$target" ];then
  curl -fLsS --connect-timeout 10 --max-time 120 --max-filesize 120000000 --retry 2 "$root/resolve/$pin/model.safetensors" >"$target.tmp"
  python3 - "$target.tmp" >>raw/data-layout.txt <<'PY'
import json,struct,sys
from pathlib import Path
p=Path(sys.argv[1])
with p.open("rb") as f:
 n=struct.unpack("<Q",f.read(8))[0];assert 0<n<=1<<20
 h=json.loads(f.read(n))
 for k,v in h.items():
  if k!="__metadata__": assert v["data_offsets"][1]+n+8<=p.stat().st_size
 print(p.stat().st_size,sorted({v["dtype"] for k,v in h.items() if k!="__metadata__"}),len(h)-1)
PY
  mv "$target.tmp" "$target"
 fi
 printf '%s %s\n' "$step" "$pin"
done >raw/revisions.txt
sha256sum fixtures/*.safetensors >raw/input-pins.txt
