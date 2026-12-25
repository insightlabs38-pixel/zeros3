#!/bin/bash
W="$1";G="$2";P="$W/remoteseed1168-study";D="$W/fixture-tmp-1168/src";B="$W/fixture-tmp-1168/testbin"
export GOTMPDIR="$W/fixture-tmp-1168/gotmp" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1168_ROOT="$W"
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
git hash-object "$D/zeros3.go">"$P/engine.txt"
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit";test "$r" = 0 || exit "$r"
# Preserve the actual native disk-cache free-space floor; choose a filesystem
# with adequate headroom rather than overriding the floor.
# The compiler no longer needs its derived cache after the binary is built.
# This is under the shared serial build lock; no fixtures or receipts are deleted.
df -B1 /tmp > "$P/pre-derived-cache-prune.txt"
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -printf '%s\n' | awk '{s+=$1;n++}END{print n,s}' > "$P/derived-cache-prune-inventory.txt"
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -delete
df -B1 /tmp > "$P/post-derived-cache-prune.txt"
RUNTIME=$(python - "$W/fixture-tmp-1168/runtime" /tmp <<'PYF'
import os,sys
for p in sys.argv[1:]:
 v=os.statvfs(p);total=v.f_blocks*v.f_frsize;free=v.f_bavail*v.f_frsize
 floor=min(max(4<<20,min(256<<20,total//100)),total//4)
 if free>=2*floor+(128<<20):
  print(p)
  break
PYF
)
if [ -z "$RUNTIME" ];then echo "insufficient native space-floor headroom for whole cache policy test" > "$P/panel.txt";echo 75 > "$P/panel.exit";rm -f "$B";exit 75;fi
df -B1 "$RUNTIME" > "$P/runtime-filesystem.txt"
(cd "$D";GOTMPDIR="$RUNTIME" TMPDIR="$RUNTIME" GOGC=90 "$B" -test.run '^TestBacklogRemoteSeed1168$' -test.v -test.timeout=20m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";rm -f "$B";exit "$r"
