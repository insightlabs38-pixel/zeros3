#!/usr/bin/env bash
set -euo pipefail
d=$1;mkdir -p "$d"
if ! test -f "$d/vertexfilter.cpp";then curl -fsSL --max-time 30 https://raw.githubusercontent.com/zeux/meshoptimizer/f2b5da2c1fbc763a63f273c0f26fcf7e99e974ce/src/vertexfilter.cpp -o "$d/vertexfilter.cpp";fi
echo "392e33f8581f14975b89e7a409ae5b789d3862134f8036f3c3e3b26ae9ed084d  $d/vertexfilter.cpp"|sha256sum -c -
