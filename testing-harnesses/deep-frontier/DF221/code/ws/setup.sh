#!/bin/sh
# setup.sh SRC_ROOT WS_ROOT: one Bazel workspace per upstream release (sources from PyPI sdists, sha256 in raw/sources.txt).
set -e
src=$1; ws=$2; here=$(cd "$(dirname "$0")" && pwd)
mk() { # name source-dir build-file
  rm -rf "$ws/$1"; mkdir -p "$ws/$1"; cp -a "$2/." "$ws/$1/"; cp "$here/$3" "$ws/$1/BUILD"; cp "$here/dist.bzl" "$ws/$1/"
  printf 'workspace(name = "df221")\n' > "$ws/$1/WORKSPACE"
}
mk brotli-1.1.0 "$src/Brotli-1.1.0/Brotli-1.1.0" brotli.BUILD
mk brotli-1.2.0 "$src/brotli-1.2.0/brotli-1.2.0" brotli.BUILD
mk libuv-1.46.0 "$src/uvloop-0.19.0/uvloop-0.19.0/vendor/libuv" libuv.BUILD
mk libuv-1.48.0 "$src/uvloop-0.21.0/uvloop-0.21.0/vendor/libuv" libuv.BUILD
# The held-out project (code/HOLDOUT.md): cmark-gfm 0.29.0.gfm.6 and .13 from the cmarkgfm sdists 2022.10.27 and 2025.10.22.
if [ -d "$src/cmarkgfm-2025.10.22" ]; then
  mk cmark-2022.10.27 "$src/cmarkgfm-2022.10.27/cmarkgfm-2022.10.27" cmark.BUILD
  mk cmark-2025.10.22 "$src/cmarkgfm-2025.10.22/cmarkgfm-2025.10.22" cmark.BUILD
fi
