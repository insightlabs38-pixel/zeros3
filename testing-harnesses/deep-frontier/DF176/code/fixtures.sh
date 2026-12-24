#!/bin/bash
# Small images made by qemu-img and qemu-io, with the SHA-256 of every state as qemu-img reads it (states.txt).
# base.qcow2 (4 KiB clusters, half of them compressed) has snapshots one, two; over.qcow2 lies over it, is larger, and
# has snapshot three; v2.qcow2 is version 2; zstd.qcow2 has zstd clusters. usage: fixtures.sh OUTDIR
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd); cd "$1"; rm -f *.qcow2 states.txt
gen() { python3 - "$here" "$@" <<'P'
import sys; sys.path.insert(0, sys.argv[1]); import golden
sys.stdout.buffer.write(golden.cluster(int(sys.argv[2]), int(sys.argv[3]), int(sys.argv[4])))
P
}
T=$(mktemp -d); trap 'rm -rf $T' EXIT
q() { qemu-io -f qcow2 "$@" >/dev/null; }
{ gen 6 150000 11; head -c 60000 /dev/zero; gen 0 90000 12; gen 1 9000 13; } > $T/a; truncate -s 1M $T/a
qemu-img convert -c -f raw -O qcow2 -o cluster_size=4k $T/a base.qcow2
gen 0 30000 14 > $T/b; q -c "write -s $T/b 512k 30000" -c "write -z 40k 16k" -c "discard 100k 8k" base.qcow2
sum() { qemu-img convert "${@:2}" -O raw $T/s; echo "$1 $(sha256sum < $T/s | cut -d' ' -f1) $(stat -c %s $T/s)" >> states.txt; }
qemu-img snapshot -c one base.qcow2; sleep 1.1
q -c "write -P 7 60k 5k" -c "write -P 9 513k 1k" base.qcow2
qemu-img snapshot -c two base.qcow2
q -c "write -P 11 60k 1k" -c "write -z 700k 100k" -c "write -P 3 1020k 4k" base.qcow2
qemu-img create -q -f qcow2 -b base.qcow2 -F qcow2 -o cluster_size=8k over.qcow2 1228800
q -c "write -P 21 59k 2k" -c "write -z 8k 8k" -c "write -P 22 1100k 10k" over.qcow2
qemu-img snapshot -c three over.qcow2
q -c "write -P 23 0 1k" -c "discard 1096k 16k" over.qcow2
sum base:one -f qcow2 -l snapshot.name=one base.qcow2; sum base:two -f qcow2 -l snapshot.name=two base.qcow2; sum base: -f qcow2 base.qcow2
sum over:three -f qcow2 -l snapshot.name=three over.qcow2; sum over: -f qcow2 over.qcow2
truncate -s 300k $T/a; qemu-img convert -c -f raw -O qcow2 -o cluster_size=16k,compat=0.10 $T/a v2.qcow2; sum v2: -f qcow2 v2.qcow2
qemu-img convert -c -f raw -O qcow2 -o cluster_size=16k,compression_type=zstd $T/a zstd.qcow2; sum zstd: -f qcow2 zstd.qcow2
