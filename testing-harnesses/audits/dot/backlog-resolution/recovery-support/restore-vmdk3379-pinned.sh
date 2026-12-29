#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
bash recovery-support/restore-qemu-normal3369.sh
dir="$base/zs-vmdk3374";mkdir -p "$dir"
fetch(){ local url=$1 path=$2 sha=$3;if ! test -f "$path";then curl -fLsS --max-time 90 "$url" -o "$path";fi;echo "$sha  $path"|sha256sum -c;}
fetch https://raw.githubusercontent.com/qemu/qemu/v10.0.0/block/vmdk.c "$dir/qemu-vmdk.c" a6147b17b9c3c8c38617d29f87d1ea9b04833a1673e3ff743d9f9da062ef9009
fetch https://raw.githubusercontent.com/libyal/libvmdk/72e6c0594af91618699fb56f4850300f5080c994/documentation/VMWare%20Virtual%20Disk%20Format%20%28VMDK%29.asciidoc "$dir/libvmdk-format.adoc" 0c1fbd6ca8c50da809e586a45abd7907a11926424079bc98f3352833de2c4fc4
fetch https://raw.githubusercontent.com/log2timeline/dfvfs/9c59dd23901e7ba3e5e45be5f66cc34add6e5b95/test_data/ext2.vmdk "$dir/ext2.vmdk" 578b5f75af790030113a92c4227c6e53dad53a17e65cb491781dc75b3cef31f8
if python - "$base" <<'PY'
import json,hashlib,pathlib,sys
d=pathlib.Path(sys.argv[1])/'zs-vmdk3377'
for r in json.load(open('studies/3377/out/result.json'))['receipts']:
 p=d/r['file'];assert p.is_file() and hashlib.sha256(p.read_bytes()).hexdigest()==r['wire_sha']
PY
then exit 0;fi
python studies/3377/normalize.py "$base" > "$dir/reproduced.json";cmp "$dir/reproduced.json" studies/3377/out/result.json
