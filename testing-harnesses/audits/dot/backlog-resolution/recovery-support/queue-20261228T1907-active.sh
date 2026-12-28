#!/usr/bin/env bash
# Active-only recovery checkpoint: do not replay completed historical studies.
# Launch only when no previous native work owns the lock.
set -uo pipefail
cd /tmp/zs-resume || exit 2
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
source=/tmp/zs-base235/zeros3.go
blob=1baf52aba7b0f17a40d9b176629462465becff13
test "$(git hash-object "$source")" = "$blob" || { echo 'exact owner not restored';exit 2; }
exec 9>/tmp/native-stage-0329.lock
flock -n 9 || { echo 'Existing native worker owns lock; do not duplicate';exit 0; }
# Compare hydrated active input hashes before running anything. A mismatch is
# a per-study recovery issue, not permission to use older immutable variant.
python recovery-support/verify-active-inputs-20261228T1900.py || echo 'Check active input mismatch and subsequent superseding receipt before affected study.'
validinputs(){ python - "$1" <<'PY'
import pathlib,hashlib,json,sys
n=sys.argv[1]
for r in json.load(open('recovery-support/active-inputs-20261228T1900.json'))['rows']:
 if not r['local'].startswith('studies/'+n+'/'):continue
 p=pathlib.Path(r['local'])
 if not p.is_file():print('missing exact',p,r['remote']);sys.exit(1)
 b=p.read_bytes();h=hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()
 if h!=r['sha']:print('mismatched input; check superseding checkpoint',p,r['remote']);sys.exit(1)
PY
}
# Restore only actual active dependencies. A failed fixture restore will not
# stop unrelated studies; each task tests its own prerequisites.
restore(){ bash "recovery-support/$1" || { echo "Fixture restore pending: $1";return 1; }; }
cog=0;sparse=0;geo=0;dim=0;nd=0;mix=0;pcdc=0;file=0
if ! test -d "$base/zs-tiledb-lifecycle2920";then python studies/2932/restore.py "$base" || echo "Lifecycle source restore pending";fi
if ! test -d "$base/zs-tiledb-metascale2939";then python studies/2943/restore.py "$base" || echo "Metadata source restore pending";fi
restore restore-cog3062.sh && cog=1
if test "$cog" = 1;then restore restore-cog3067.sh && sparse=1;fi
restore restore-tiff-nodata3114.sh && nd=1
if test "$cog" = 1;then
 restore restore-geoparquet3118.sh && geo=1
 restore restore-parquet-cdc3132.sh && pcdc=1
 if restore restore-cog-history3110.sh;then restore restore-file-reference3138.sh && file=1;fi
fi
restore restore-geodim3122.sh && dim=1
restore restore-tiledb-mixedhistory3127.sh && mix=1
# terminal stage proof (including real failures) is never silently rerun.
# A known environment-only build failure may be retried once with the pinned
# cache/temp setup; previous output is retained, and source/test inputs match.
prepare(){ local n=$1 d="studies/$1/out" phase status
 if test -f "$d/qualification.exit";then echo "Study $n terminal $(cat "$d/qualification.exit")";return 1;fi
 validinputs "$n" || return 1
 for phase in build producer-update panel race-build race;do
  if test -f "$d/$phase.exit" && test "$(cat "$d/$phase.exit")" != 0;then
   if { test "$phase" = build || test "$phase" = race-build; } && grep -qE 'failed to initialize build cache|no space left on device|read-only file system' "$d/$phase.txt" && ! test -e "studies/$n/environment-retry-used";then
    mv "$d" "studies/$n/out-env-$(date -u +%Y%m%dT%H%M%S)";touch "studies/$n/environment-retry-used";return 0
   fi
   echo "Study $n retained failure $phase=$(cat "$d/$phase.exit")";return 1
  fi
 done
 if test -d "$d";then mv "$d" "studies/$n/out-interrupted-$(date -u +%Y%m%dT%H%M%S)";fi
 return 0
}
ref(){ local n=$1 re=$2
 if prepare "$n";then bash recovery-support/qualify-reference.single-20261226T1617.sh "$source" "$blob" "studies/$n" "$re" owner_helpers1467_test.go "studies/$n/out" || true;fi
}
dependent(){ local n=$1 runner=$2
 if prepare "$n";then bash "recovery-support/$runner" || true;fi
}
if test "$cog" = 1 && test "$sparse" = 1 && test "$nd" = 1;then dependent 3117 run-3117-after-3069.sh;fi
if test "$geo" = 1 && test "$dim" = 1;then
 ref 3121 '^TestBacklogNativeGeoParquetFooter3121$'
 if test -f studies/3121/out/qualification.exit && test "$(cat studies/3121/out/qualification.exit)" = 0;then dependent 3124 run-3124-native.sh;fi
fi
if test "$mix" = 1;then dependent 3128 run-3128-after-3103.sh;fi
if test "$geo" = 1 && test "$dim" = 1;then ref 3131 '^TestBacklogNativeParquetGeometryValues3131$';fi
if test "$pcdc" = 1;then ref 3134 '^TestBacklogNativeParquetProducerCDC3134$';fi
if test "$file" = 1;then ref 3139 '^TestBacklogNativeFileReferenceEconomics3139$';fi
