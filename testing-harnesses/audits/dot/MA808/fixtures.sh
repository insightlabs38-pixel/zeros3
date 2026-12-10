#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
m=ma808
fetch(){
 local url="$1" p="$2"
 if ! test -s "$p"; then
  curl --fail --silent --show-error --location --max-time 45 --retry 1 --output "$p.tmp" "$url"
  mv -f "$p.tmp" "$p"
 fi
}
fetch https://codeload.github.com/libarchive/libarchive/tar.gz/refs/tags/v3.8.1 "$m/inputs/libarchive.tar.gz"
fetch https://www.kernel.org/pub/software/scm/git/git-2.51.0.tar.gz "$m/inputs/git.tar.gz"
zstd -V
sha256sum df63.tar.gz "$m"/inputs/*.tar.gz
for n in zeros3 libarchive git; do
 src="$m/inputs/$n.tar.gz"
 if [ "$n" = zeros3 ]; then src=df63.tar.gz; fi
 d="$m/source/testing-harnesses/testdata/b2-seek/$n-source.l3.zst"
 # Generate an ordinary single frame with default window. Explicit input length
 # via a bounded temporary file preserves the nominal normal archive treatment.
 gzip -dc "$src" >"$m/tmp/$n.tar"
 zstd -q -3 -f "$m/tmp/$n.tar" -o "$d"
 rm "$m/tmp/$n.tar"
 sha256sum "$d"; wc -c "$d"
done
