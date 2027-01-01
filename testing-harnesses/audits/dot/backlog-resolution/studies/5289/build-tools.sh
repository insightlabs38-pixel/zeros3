#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/../..");cd "$r"
bash studies/5288/build-official.sh
if [[ ! -x /tmp/zs-bounds5286 ]];then /tmp/zs-go1275/go/bin/go build -o /tmp/zs-bounds5286 studies/5286/bounds.go;fi
if [[ ! -x /tmp/zs-frame5286 ]];then
 root=$(mktemp -d /tmp/zstd-compose5289.XXXXXX);trap 'rm -rf -- "$root"' EXIT
 curl -fsSL --retry 2 --max-time 90 https://codeload.github.com/facebook/zstd/tar.gz/refs/tags/v1.5.7 -o "$root/source.tar.gz"
 printf '37d7284556b20954e56e1ca85b80226768902e2edabd3b649e9e72c0c9012ee3  %s\n' "$root/source.tar.gz"|sha256sum -c -
 tar -xzf "$root/source.tar.gz" -C "$root";d="$root/zstd-1.5.7"
 cc -O2 -I"$d/lib" -I"$d/lib/common" -I"$d/contrib/seekable_format" studies/5286/frame.c "$d/contrib/seekable_format/zstdseek_compress.c" "$d/lib/common/xxhash.c" -lzstd -o /tmp/zs-frame5286
fi
