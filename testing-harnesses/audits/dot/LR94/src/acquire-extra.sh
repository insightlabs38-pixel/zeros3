#!/bin/sh
set -eu
out=$1
mkdir -p "$out"
loghub=dd61d0952749ee7963bde24220d1be5ede023033
for n in Spark BGL Zookeeper Thunderbird; do
 curl --fail --silent --show-error --location --max-time 30 \
  "https://raw.githubusercontent.com/logpai/loghub/$loghub/$n/${n}_2k.log" -o "$out/extra-${n}.bin"
done
(cd "$out"; sha256sum extra-*.bin)
