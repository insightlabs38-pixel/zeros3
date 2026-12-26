#!/bin/bash
# images.sh TREES OUT MB: an ext4 image of every release directory, with the list of its files beside it.
set -e
mkdir -p "$2"
for d in "$1"/*/; do
  n=$(basename "$d"); f="$2/$n.img"
  truncate -s "$3M" "$f"
  E2FSPROGS_FAKE_TIME=1700000000 mke2fs -q -t ext4 -b 4096 -U 11111111-2222-3333-4444-555555555555 -E hash_seed=11111111-2222-3333-4444-555555555555,lazy_itable_init=0,lazy_journal_init=0 -d "$d" "$f"
  (cd "$d" && find . -type f -print0 | sort -z | xargs -0 sha256sum) | python3 -I -c 'import sys,json; print(json.dumps({"release":sys.argv[1],"files":[l.rstrip("\n").split("  ",1)[::-1] for l in sys.stdin]}))' "$n" > "$2/$n.json"
done
