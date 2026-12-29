#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
d="$base/zs-exfat3435";p="$base/zs-fat3429";mkdir -p "$d" "$p/root"
get(){ local file="$1" sha="$2" url="$3"; if ! test -f "$file" || ! echo "$sha  $file" | sha256sum -c --status;then curl -fL --retry 2 "$url" -o "$file";fi;echo "$sha  $file"|sha256sum -c; }
get "$d/fs.exfat.xz" 6aa8868301b0288cd3f9d751c1779fd79570f7cb1bb9568d70d0a27d74c00d70 https://raw.githubusercontent.com/eribertomota/forensics-samples/b938bbea0d8bec5c1795433cf6227bedd9623532/fs.exfat.xz
if ! test -f "$d/fs.exfat" || ! echo "98d518601199a32054158bb3a759e12b554fd2ebcc5960541caf9e1a907198d0  $d/fs.exfat"|sha256sum -c --status;then xz -dc "$d/fs.exfat.xz" > "$d/fs.exfat";fi
echo "98d518601199a32054158bb3a759e12b554fd2ebcc5960541caf9e1a907198d0  $d/fs.exfat"|sha256sum -c
if ! test -f "$d/partition.img" || ! echo "11ffac5f245319512fb5904c722afc6d8d744b0be892784d6d830cd9c2d94af6  $d/partition.img"|sha256sum -c --status;then dd if="$d/fs.exfat" of="$d/partition.img" bs=512 skip=2048 count=100352 status=none;fi
echo "11ffac5f245319512fb5904c722afc6d8d744b0be892784d6d830cd9c2d94af6  $d/partition.img"|sha256sum -c
get "$p/exfatprogs_1.2.9-1+deb13u1_amd64.deb" b48c77643a13fa6e33d362b993a251c6528cfec158b772b1d115df59117be32f https://deb.debian.org/debian/pool/main/e/exfatprogs/exfatprogs_1.2.9-1+deb13u1_amd64.deb
dpkg-deb -x "$p/exfatprogs_1.2.9-1+deb13u1_amd64.deb" "$p/root"
wheel=$(find "$d" -maxdepth 1 -name 'libfsfat_python-20261226-cp312-*.whl' -print -quit)
if test -z "$wheel";then python -m pip download --no-deps --only-binary=:all: --dest "$d" libfsfat-python==20261226;wheel=$(find "$d" -maxdepth 1 -name 'libfsfat_python-20261226-cp312-*.whl' -print -quit);fi
echo "e0661f113067fce09c80b4b24b3a73b91d1f90af3ed61706c72133852f25602a  $wheel"|sha256sum -c
if ! test -d "$d/pylib";then python -m pip install --no-deps --target "$d/pylib" "$wheel";fi
wheel="$d/fattools-1.1.23-py3-none-any.whl"
if ! test -f "$wheel";then python -m pip download --no-deps --only-binary=:all: --dest "$d" FATtools==1.1.23;fi
echo "b5622b49db170b00b71abe8ace25783799fe47baa52a307ec8f3d5fdc103354e  $wheel"|sha256sum -c
if ! test -d "$d/fattools";then python -m pip install --no-deps --target "$d/fattools" "$wheel";fi
bash recovery-support/restore-vhd3361.sh
mkdir -p "$d/actual3440a"
if ! test -f "$d/actual3440a/actual.img" || ! echo "bd97ef2623a258fb64e0d653e3cdb5050e6b83d3f66ca1413b7810f612ccb3cc  $d/actual3440a/actual.img"|sha256sum -c --status;then
 PYTHONPATH="$d/fattools" python studies/3440/producer.py "$base" "$d/actual3440a" > "$d/actual3440a/reproduced.json"
 cmp "$d/actual3440a/reproduced.json" studies/3440/out/producer-a.json
fi
echo "bd97ef2623a258fb64e0d653e3cdb5050e6b83d3f66ca1413b7810f612ccb3cc  $d/actual3440a/actual.img"|sha256sum -c
