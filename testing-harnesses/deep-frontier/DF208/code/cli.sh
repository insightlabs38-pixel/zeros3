#!/bin/sh
# cli.sh NEW PIN DIR: the workflow of OPERATIONS "Working on a branch of a tree" with built commands, on a store, on a server, and in a mount if the host lets it.
set -eu
new=$1; pin=$2; d=$3; rm -rf "$d"; mkdir -p "$d/src/a/b" "$d/src/etc"; cd "$d"
say() { echo "== $*"; }
id() { python3 -c 'import json,sys; x=json.load(sys.stdin); print(x.get("tree") or x["root"]["tree"])'; }
field() { python3 -c 'import json,sys; print(json.load(sys.stdin)["'"$1"'"])'; }
for i in 1 2 3; do echo "file $i" > src/a/b/f$i; done; echo x=1 > src/etc/app.conf; ln src/a/b/f1 src/hard
for v in $(env | grep -o "^AWS_[A-Z_]*"); do unset $v; done
work() { # flags of where the store is
	T=$($new tree import "$@" src | id); F=$($new tree fork "$@" "$T" | id)
	rm -rf work track; $new tree export "$@" -track track -out work "$F" > /dev/null
	mv work/a work/lib; echo changed > work/lib/b/f2; echo x=branch > work/etc/app.conf
	$new tree sync "$@" -track track work "$F" | grep -o '"moved": *[0-9]*'
	echo x=tree | $new tree write "$@" "$T" etc/app.conf > /dev/null; echo tree | $new tree write "$@" "$T" a/b/f3 > /dev/null
	$new tree diff "$@" -common "$T" "$F" | grep -oE '"(renamed|changed)": [0-9]+'
	$new tree merge "$@" "$T" "$F" > out.json && { echo "no conflict?"; exit 1; } || true
	grep -oE '"(kind|path)": "[^"]*"' out.json | sort -u
	$new tree merge "$@" -resolve etc/app.conf=theirs "$T" "$F" | field status
	for f in lib/b/f1 lib/b/f2 lib/b/f3 etc/app.conf hard; do echo "$f: $($new tree cat "$@" "$T" $f)"; done
	$new tree merge "$@" "$F" "$T" | field status
}
say offline; work -store st
$new verify -deep -store st | grep -iE '"ok"|OK' | head -1
say "the pin refuses the marked store"; $pin tree list -store st 2>&1 | head -1 | cut -c1-160
say mount
mkdir -p mnt
if $new mount -store st -rw "tree:$F" mnt 2> mount.txt & m=$!; i=0; while [ $i -lt 40 ] && ! mountpoint -q mnt; do sleep 0.1; i=$((i+1)); done; mountpoint -q mnt; then
	mv mnt/lib/b/f1 mnt/moved; echo "from the mount" >> mnt/moved; umount mnt; wait $m || true
	$new tree merge -store st "$T" "$F" | field status; $new tree cat -store st "$T" moved
else
	kill $m 2>/dev/null || true; echo "not here: $(head -1 mount.txt)"
fi
$new tree check -store st "$T" > /dev/null && echo checked
say server
$new serve -store st -addr 127.0.0.1:9218 > /dev/null 2> log & p=$!; trap 'kill $p; wait $p || true' EXIT
until $new tree list -endpoint http://127.0.0.1:9218 > /dev/null 2>&1; do sleep 0.05; done
work -endpoint http://127.0.0.1:9218
