#!/bin/bash
W="$1";G="$2";Q="$W/seedcost1169-native";D="$W/fixture-tmp-1169";B="$D/testbin"
export GOTMPDIR="$D/gotmp" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1169_ROOT="$W" ZEROS3_BACKLOG_1169_VARIANT=candidate
build(){ find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
 (cd "$D/candidate";go test -c "$@" -o "$B" *.go)> "$Q/$ST-build.txt" 2>&1;r=$?;echo "$r">"$Q/$ST-build.exit";test "$r" = 0 || exit "$r";}
select_runtime(){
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
 if [ -z "$RUNTIME" ];then echo "actual native space-floor safety headroom unavailable" > "$Q/$ST.txt";echo 75 > "$Q/$ST.exit";rm -f "$B";exit 75;fi
 df -B1 "$RUNTIME" > "$Q/$ST-runtime-filesystem.txt"
}
ST=identity;build
(cd "$D/candidate";GOTMPDIR="$D/runtime" TMPDIR="$D/runtime" GOGC=90 ZEROS3_PRODUCER_UPDATE=1 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=20m)> "$Q/$ST.txt" 2>&1;r=$?;echo "$r">"$Q/$ST.exit";test "$r" = 0 || exit "$r";rm -f "$B"
ST=qual;build;select_runtime
(cd "$D/candidate";GOTMPDIR="$RUNTIME" TMPDIR="$RUNTIME" GOGC=90 "$B" -test.run '^(TestDF45ProducerIdentity|TestBacklogRemoteSeed1169)$' -test.v -test.timeout=25m)> "$Q/$ST.txt" 2>&1;r=$?;echo "$r">"$Q/$ST.exit";test "$r" = 0 || exit "$r";rm -f "$B"
ST=race;build -race;select_runtime
(cd "$D/candidate";GOTMPDIR="$RUNTIME" TMPDIR="$RUNTIME" GOGC=55 "$B" -test.run '^TestBacklogRemoteSeed1169$/(elf-holdout|mixed-holdout)/limit=(4194304|12582912|20971520)/rot=0$' -test.v -test.timeout=25m)> "$Q/$ST.txt" 2>&1;r=$?;echo "$r">"$Q/$ST.exit";rm -f "$B";exit "$r"
