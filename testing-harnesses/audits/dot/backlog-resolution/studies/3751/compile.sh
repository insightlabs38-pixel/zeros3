#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
# exact upstream algorithm sources; local minimal standard-library shims only for
# unavailable transitive dependencies. This is not a released Iceberg binary.
out="${1:?classes dir}";mkdir -p "$out"
java -m jdk.compiler/com.sun.tools.javac.Main -d "$out" official/{MumblingBitmap,PFOREncoding,BitPacking,ByteBuffers,ManifestBitmap,MutableBitmap}.java shims/*.java Harness.java
