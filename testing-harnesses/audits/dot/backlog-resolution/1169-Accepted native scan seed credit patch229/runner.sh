#!/bin/bash
W="$1";G="$2";Q="$W/seedcost1169-native";D="$W/fixture-tmp-1169";B="$D/testbin"
export GOTMPDIR="$D/gotmp" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1169_ROOT="$W"
for variant in stock candidate; do
 find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
 git hash-object "$D/$variant/zeros3.go">"$Q/$variant-engine.txt"
 (cd "$D/$variant";go test -c -o "$B" *.go)> "$Q/$variant-build.txt" 2>&1;r=$?;echo "$r">"$Q/$variant-build.exit";test "$r" = 0 || exit "$r"
 # Build complete; only regenerable compiler cache files are reclaimed.
 find /tmp/zs135-gocache -type f -name '*-d' -size +1M -delete
 RUNTIME=$(python - "$D/runtime" /tmp <<'PYF'
import os,sys
for p in sys.argv[1:]:
 v=os.statvfs(p);total=v.f_blocks*v.f_frsize;free=v.f_bavail*v.f_frsize
 floor=min(max(4<<20,min(256<<20,total//100)),total//4)
 if free>=2*floor+(128<<20):
  print(p);break
PYF
 )
 if [ -z "$RUNTIME" ];then echo "insufficient actual native space-floor headroom" > "$Q/$variant-panel.txt";echo 75 > "$Q/$variant-panel.exit";rm -f "$B";exit 75;fi
 df -B1 "$RUNTIME" > "$Q/$variant-runtime-filesystem.txt"
 (cd "$D/$variant";GOTMPDIR="$RUNTIME" TMPDIR="$RUNTIME" GOGC=90 ZEROS3_BACKLOG_1169_VARIANT="$variant" "$B" -test.run '^TestBacklogRemoteSeed1169$' -test.v -test.timeout=20m)> "$Q/$variant-panel.txt" 2>&1;r=$?;echo "$r">"$Q/$variant-panel.exit";rm -f "$B";test "$r" = 0 || exit "$r"
done
