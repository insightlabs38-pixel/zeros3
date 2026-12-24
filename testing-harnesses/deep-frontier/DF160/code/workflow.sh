#!/bin/sh
# workflow.sh ZEROS3 WORKDIR SOURCE_DIR: a disk image goes in, is edited, snapshotted in use, survives SIGKILL after a flush and comes out, by
# qemu-img, qemu-io, nbdcopy and e2fsck only. Every step is compared with a plain file that got the same requests.
set -eu
Z=$1; W=$2; SRC=$3; EP=http://127.0.0.1:19161
rm -rf "$W"; mkdir -p "$W"; cd "$W"
trap 'kill $P 2>/dev/null || true' EXIT
up() { "$Z" serve -store st -addr 127.0.0.1:19161 -nbd "$W/s" -nbd-write 2>>log & P=$!; until curl -s -o /dev/null $EP/ && qemu-img info "$(u x)" 2>&1 | grep -q available; do sleep .05; done; }
u() { echo "nbd+unix:///$1?socket=$W/s"; }
num() { python3 -c "import json,sys; print(json.load(sys.stdin)['$1'])"; }
same() { qemu-img compare -f raw -F raw "$1" "$2" >/dev/null && nbdcopy "$2" - | cmp - "$1" && echo "exact: $3"; }
truncate -s 256M disk; mke2fs -q -F -t ext4 -d "$SRC" disk
up; V=$("$Z" volume create -endpoint $EP -size 256M | num volume)
nbdcopy --flush disk "$(u $V)"; same disk "$(u $V@head)" "nbdcopy in, head out"
qemu-img convert -n -f raw -O raw disk "$(u $V)"; same disk "$(u $V)" "qemu-img convert over it"
edit() { for t in edited "$(u $V)"; do qemu-io -f raw -c 'write -P 7 1000k 77k' -c 'write -P 9 -f 3333504 512' -c 'write -z -u 8M 3M' -c 'write -z 20M 1M' -c "aio_write -P $1 30M 1M" -c "aio_write -P 3 31M 64k" -c aio_flush -c flush "$t" >/dev/null; done; }
cp --sparse=always disk edited; edit 5; same edited "$(u $V)" "qemu-io edits"
nbdcopy disk "$(u $V)"                       # the image again; then a snapshot while qemu-io holds the disk
mkfifo in; qemu-io -f raw "$(u $V)" <in >/dev/null & Q=$!; exec 3>in
echo 'write -P 1 200M 4k' >&3; echo flush >&3; sleep 1
G=$("$Z" volume publish -endpoint $EP $V | num generation)
echo 'write -P 2 200M 4k' >&3; exec 3>&-; wait $Q
cp --sparse=always disk snap; qemu-io -f raw -c 'write -P 1 200M 4k' snap >/dev/null
same snap "$(u $V@$G)" "generation $G, published in use"
qemu-img convert -f raw -O qcow2 "$(u $V@$G)" b.qcow2; qemu-img check -q b.qcow2; qemu-img compare b.qcow2 snap
( sleep 1; kill -9 $P ) & qemu-io -f raw -c 'write -P 6 100M 1M' -c flush -c 'write -P 8 120M 1M' -c 'sleep 1500' "$(u $V)" >/dev/null 2>&1 || true; wait || true
up; cp --sparse=always snap want; qemu-io -f raw -c 'write -P 2 200M 4k' -c 'write -P 6 100M 1M' want >/dev/null
qemu-io -r -f raw -c 'read -P 6 100M 1M' "$(u $V)" | grep -q "read 1048576" && echo "flushed before SIGKILL: there"
qemu-io -f raw -c 'write -P 0 120M 1M' -c flush "$(u $V)" >/dev/null; qemu-io -f raw -c 'write -P 0 120M 1M' want >/dev/null; same want "$(u $V)" "after SIGKILL"
"$Z" nbd -endpoint $EP -listen "$W/r" -write $V 2>>log & R=$!; until [ -S r ]; do sleep .05; done
nbdcopy --flush disk "nbd+unix:///?socket=$W/r"; same disk "$(u $V@head)" "nbdcopy through zeros3 nbd"
e2fsck -fn "disk" >/dev/null 2>&1; nbdcopy "$(u $V@head)" back; e2fsck -fn back >/dev/null 2>&1 && echo "e2fsck: clean"
kill $R; wait $R || true; kill $P; wait $P || true
"$Z" volume export -store st -out native $V >/dev/null; cmp native disk && echo "exact: native export"
"$Z" verify -deep -store st >/dev/null && echo "verify -deep: ok"
cd /; rm -rf "$W"
