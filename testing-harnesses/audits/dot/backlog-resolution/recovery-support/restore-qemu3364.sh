#!/usr/bin/env bash
set -euo pipefail
base=/workspace/scratch/59970b1bf780/zs-qemu3364;mkdir -p "$base";cd "$base"
fetch(){ local path=$1 file=$2 sha=$3;if ! test -f "$file";then curl -fLsS --max-time 90 "https://deb.debian.org/debian/$path" -o "$file";fi;echo "$sha  $file"|sha256sum -c;}
fetch 'pool/main/q/qemu/qemu-utils_10.0.13+ds-0+deb13u1_amd64.deb' qemu-utils.deb 6d31339b1630153fe7c5f8a51426b8fa6ce35731aeb015a84f2d333c4e4dca30
fetch 'pool/main/liba/libaio/libaio1t64_0.3.113-8+b1_amd64.deb' libaio.deb 490c8a2d116001a5f3b0a6d7a7aabf6a7b629366590dc5c3f75b078e931dd129
fetch 'pool/main/libu/liburing/liburing2_2.9-1_amd64.deb' liburing.deb 4b589c00c7a51172aace2cb2fb3d3ff32daf86c644023126dcfcaa840cc941ea
if ! test -x root/usr/bin/qemu-img || ! test -f root/usr/lib/x86_64-linux-gnu/libaio.so.1t64 || ! test -f root/usr/lib/x86_64-linux-gnu/liburing.so.2;then for f in qemu-utils.deb libaio.deb liburing.deb;do dpkg-deb -x "$f" root;done;fi
export LD_LIBRARY_PATH="$PWD/root/usr/lib/x86_64-linux-gnu:$PWD/root/lib/x86_64-linux-gnu"
root/usr/bin/qemu-img --version
