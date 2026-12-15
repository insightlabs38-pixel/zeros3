#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
d="$PWD/ma3818/tmp"
base="$PWD/ma3790/tmp"
mkdir -p "$d"
if [[ -s "$d/ofs.pack" && -s "$d/ofs.sha256" ]];then (cd "$d"; sha256sum -c ofs.sha256);exit 0;fi
s=$(mktemp -d "$d/pure-git.XXXXXX")
trap 'rm -rf -- "$s"' EXIT
export GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null
git init -q --bare --object-format=sha1 "$s"
git -C "$s" index-pack --strict --stdin <"$base/default.pack" >/dev/null
git -C "$s" pack-objects --stdout --delta-base-offset --window=24 --depth=16 --threads=1 <"$base/ids" >"$d/ofs.pack.tmp"
git -C "$s" index-pack --strict --stdin <"$d/ofs.pack.tmp" >/dev/null
mv -- "$d/ofs.pack.tmp" "$d/ofs.pack"
(cd "$d"; sha256sum ofs.pack >ofs.sha256)
