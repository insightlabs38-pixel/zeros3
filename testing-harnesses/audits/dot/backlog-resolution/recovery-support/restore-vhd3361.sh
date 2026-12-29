#!/usr/bin/env bash
set -euo pipefail
base=/workspace/scratch/59970b1bf780/zs-vhd3360;mkdir -p "$base";cd "$base"
for f in ext2.raw ext2.vhd ext2.vhdx;do if ! test -f "$f";then curl -fLsS --max-time 90 "https://raw.githubusercontent.com/log2timeline/dfvfs/9c59dd23901e7ba3e5e45be5f66cc34add6e5b95/test_data/$f" -o "$f";fi;done
printf '%s\n' 'a6c2f0e39afe6c6ab432ca5465349fcefe8dc944398e97b2d957d3f89dbb5d80  ext2.raw' '225f16a8d65ba442fbd9958606b60bb6001b33be024b90661baffd67f3210230  ext2.vhd' 'd729323aafb2a7473e39abe9382076014d99a0c16e8333b9decbd81d355b1087  ext2.vhdx'|sha256sum -c
wheel=libvhdi_python-20260901-cp312-cp312-manylinux2014_x86_64.manylinux_2_17_x86_64.manylinux_2_28_x86_64.whl
if ! test -f "$wheel";then curl -fLsS --max-time 90 "https://files.pythonhosted.org/packages/a8/c0/2e3285ae907ba7b8de077e69e8ad7480375f8ae39a8b1a212206892e98bf/$wheel" -o "$wheel";fi
echo "533572c92ea7c930363e13e93e14c8df2d259dce2d47befa0d7208fbe799bd64  $wheel"|sha256sum -c
if ! test -f wheel/pyvhdi.cpython-312-x86_64-linux-gnu.so;then python - "$wheel" <<'PY'
import sys,zipfile
with zipfile.ZipFile(sys.argv[1])as z:z.extractall('wheel')
PY
fi
cd /tmp/zs-resume
python studies/3361/images.py "$base" > "$base/reproduced.json";cmp "$base/reproduced.json" studies/3361/out/result.json
