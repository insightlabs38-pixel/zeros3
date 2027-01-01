#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/../..");cd "$r"
if [[ -x /tmp/zs-seekable5282 ]]&&test "$(/tmp/zs-seekable5282 version)" = 1.5.7;then exit 0;fi
root=$(mktemp -d /tmp/zstd-ref5288.XXXXXX);trap 'rm -rf -- "$root"' EXIT
curl -fsSL --retry 2 --max-time 90 https://codeload.github.com/facebook/zstd/tar.gz/refs/tags/v1.5.7 -o "$root/source.tar.gz"
printf '37d7284556b20954e56e1ca85b80226768902e2edabd3b649e9e72c0c9012ee3  %s\n' "$root/source.tar.gz"|sha256sum -c -
tar -xzf "$root/source.tar.gz" -C "$root";d="$root/zstd-1.5.7"
cc -O2 -I"$d/lib" -I"$d/lib/common" -I"$d/contrib/seekable_format" studies/5282/harness.c "$d/contrib/seekable_format/zstdseek_compress.c" "$d/contrib/seekable_format/zstdseek_decompress.c" "$d/lib/common/xxhash.c" -lzstd -o /tmp/zs-seekable5282
test "$(/tmp/zs-seekable5282 version)" = 1.5.7
