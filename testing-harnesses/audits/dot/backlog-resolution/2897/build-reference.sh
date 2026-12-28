#!/usr/bin/env bash
set -euo pipefail
src="$1/htscodecs"
cd "$src"
# Scalar Linux/amd64 source-only qualification; do not install or link into ZeroS3.
printf '#define HTSCODECS_LITTLE_ENDIAN 1\n' >config.h
gcc -O2 -fPIC -shared -DNO_THREADS -o ../libhtscodecs-reference.so rANS_static.c rANS_static4x16pr.c rANS_static32x16pr.c pack.c rle.c utils.c -lm -pthread
sha256sum ../libhtscodecs-reference.so
