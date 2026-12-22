#!/bin/bash
# backup_hook.sh DIR EPOCH (env TOOL=restic|kopia|borg|tarzstd, REPO, BINDIR): one incremental backup per epoch.
# At epochs 7 and 11 also: retention (keep the last snapshot, prune), exact restore. Prints one JSON row.
set -euo pipefail
D=$1 E=$2; export RESTIC_PASSWORD=df125 KOPIA_PASSWORD=df125 BORG_PASSPHRASE=df125 KOPIA_CHECK_FOR_UPDATES=false
export RESTIC_CACHE_DIR=$REPO.cache KOPIA_CONFIG_PATH=$REPO.kopia.config KOPIA_CACHE_DIRECTORY=$REPO.cache KOPIA_LOG_DIR=$REPO.log BORG_BASE_DIR=$REPO.borgbase BORG_UNKNOWN_UNENCRYPTED_REPO_ACCESS_IS_OK=yes
TIMEFORMAT='%R %U %S'; R=$BINDIR/restic/restic; K=$BINDIR/kopia/kopia; B=$BINDIR/../borg145/borg; Z=$BINDIR/zstd/zstd
t(){ local x; x=$( { time "$@" >/dev/null 2>"$REPO.err"; } 2>&1 ) || { cat "$REPO.err" >&2; return 1; }; echo "$x"; }
sz(){ du -s --block-size=1 "$1" 2>/dev/null | cut -f1; }
case $TOOL in
 restic) [ $E = 0 ] && $R init -q -r $REPO; b=$(t $R -q -r $REPO backup "$D");;
 kopia) [ $E = 0 ] && { mkdir -p $REPO; $K repository create filesystem --path $REPO --cache-directory $REPO.cache; $K policy set --global --compression zstd; } >/dev/null 2>&1; b=$(t $K snapshot create "$D");;
 borg) [ $E = 0 ] && $B init -e repokey-blake2 $REPO 2>/dev/null; b=$(cd "$D"; t $B create -C zstd,3 $REPO::e$E .);;
 tarzstd) mkdir -p $REPO; rm -f $REPO/a; b=$(t bash -c "tar -C '$D' --sort=name -cf - . | $Z -q -T4 -$LEVEL --long=30 -o $REPO/a");;
esac
size=$(sz $REPO); p="0 0 0"; r="0 0 0"; after=$size; exact=null
if [ $E = 7 ] || [ $E = 11 ]; then
 case $TOOL in
  restic) p=$(t $R -q -r $REPO forget --keep-last 1 --prune);;
  kopia) p=$(t bash -c "$K snapshot list --json '$D' | python3 -Ic 'import json,sys;[print(x[\"id\"]) for x in json.load(sys.stdin)[:-1]]' | xargs -r $K snapshot delete --delete; $K maintenance run --full --safety=none");;
  borg) p=$(t bash -c "$B prune --keep-last 1 $REPO && $B compact --threshold 1 $REPO");;
 esac
 after=$(sz $REPO); sync; echo 3 > /proc/sys/vm/drop_caches; rm -rf $REPO.out; mkdir $REPO.out; C=$REPO.out
 case $TOOL in
  restic) r=$(t $R -q -r $REPO restore latest --target $REPO.out); C=$REPO.out$D;;
  kopia) r=$(t bash -c "$K snapshot restore \$($K snapshot list --json '$D' | python3 -Ic 'import json,sys;print(json.load(sys.stdin)[-1][\"id\"])') $REPO.out");;
  borg) r=$(cd $REPO.out; t $B extract $REPO::e$E);;
  tarzstd) r=$(t bash -c "$Z -q -dc --long=30 $REPO/a | tar -C $REPO.out -xf -");;
 esac
 diff -r "$D" $C >/dev/null && exact=true || exact=false; rm -rf $REPO.out
fi
j(){ echo "[$(echo $1 | tr ' ' ',')]"; }
echo "{\"tool\":\"$TOOL\",\"alloc\":$size,\"after_prune\":$after,\"backup\":$(j "$b"),\"prune\":$(j "$p"),\"restore\":$(j "$r"),\"exact\":$exact}"
