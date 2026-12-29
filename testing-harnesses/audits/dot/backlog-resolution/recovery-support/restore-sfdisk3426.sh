#!/usr/bin/env bash
set -euo pipefail
base=/workspace/scratch/59970b1bf780/zs-gpt3426;mkdir -p "$base";cd "$base"
for item in 'fdisk_2.41.5-0+deb13u1_amd64.deb:7f37094ca3f63c3a07b4431532b0bcc4aa64291e75c48cabebf41bf42ad706b1' 'libfdisk1_2.41.5-0+deb13u1_amd64.deb:7f96d173cc01787201691f80ca9b335b8c7d6cdcc6fb81011302d4a005ff5089' 'libsmartcols1_2.41.5-0+deb13u1_amd64.deb:d96bac9c8805685f2734885098a214b82950da6ebb182c27a6b7a124a0323392';do f=${item%:*};s=${item#*:};if ! test -f "$f";then curl -fLsS --max-time 90 "https://deb.debian.org/debian/pool/main/u/util-linux/$f" -o "$f";fi;echo "$s  $f"|sha256sum -c;if ! test -x root/usr/sbin/sfdisk || ! test -f root/usr/lib/x86_64-linux-gnu/libfdisk.so.1;then dpkg-deb -x "$f" root;fi;done
for f in *.deb;do dpkg-deb -x "$f" root;done
export LD_LIBRARY_PATH="$PWD/root/usr/lib/x86_64-linux-gnu:$PWD/root/lib/x86_64-linux-gnu";root/usr/sbin/sfdisk --version
