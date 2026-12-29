#!/usr/bin/env bash
set -euo pipefail
base=/workspace/scratch/59970b1bf780/zs-extfs3383;mkdir -p "$base";cd "$base"
for item in 'e2fsprogs_1.47.2-3+b12_amd64.deb:e9e638eb3e22b5f14d01ce0b28aa512a5a22fcc0e70d1c733444579b67ea236b' 'libext2fs2t64_1.47.2-3+b12_amd64.deb:9f5783fa48239e42260d41846fbc6c8b19c233251063524456096195660eaa09' 'libss2_1.47.2-3+b12_amd64.deb:c5d38d71984c1bf774c1254238636e605fc4e0dc24d853f709921eb740327f4a' 'libcom-err2_1.47.2-3+b12_amd64.deb:bd43e020b8fed399db3eebf098111f10fba4c436fff99ccad72cc7e27c9764ec';do
 f=${item%:*};sha=${item#*:};if ! test -f "$f";then curl -fLsS --max-time 80 "https://deb.debian.org/debian/pool/main/e/e2fsprogs/$f" -o "$f";fi;echo "$sha  $f"|sha256sum -c
 if ! test -x root/usr/sbin/debugfs || ! test -f root/usr/lib/x86_64-linux-gnu/libext2fs.so.2;then dpkg-deb -x "$f" root;fi
done
# Ensure all runtime libraries are extracted after a partial restore.
for f in *.deb;do dpkg-deb -x "$f" root;done
export LD_LIBRARY_PATH="$PWD/root/usr/lib/x86_64-linux-gnu:$PWD/root/lib/x86_64-linux-gnu"
root/usr/sbin/debugfs -V
