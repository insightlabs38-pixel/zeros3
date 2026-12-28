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
validinputs(){ python - "$1" <<'PY'
import pathlib,hashlib,json,sys
n=sys.argv[1]
for r in json.load(open('recovery-support/active-inputs-20261228T2010.json'))['rows']:
 if not r['local'].startswith('studies/'+n+'/'):continue
 p=pathlib.Path(r['local'])
 if not p.is_file():print('missing exact',p,r['remote']);sys.exit(1)
 b=p.read_bytes();h=hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()
 if h!=r['sha']:print('mismatched input; check superseding checkpoint',p,r['remote']);sys.exit(1)
PY
}
alp=0;hold=0;crc=0;geo=0
if bash recovery-support/restore-alp3157.sh && validinputs 3157 && validinputs 3159 && validinputs 3164 && validinputs 3163 && validinputs 3169;then alp=1;fi
if validinputs 3175 && validinputs 3158 && validinputs 3193 && validinputs 3194 && bash recovery-support/restore-alp3193.sh;then crc=1;fi
if validinputs 3175 && validinputs 3158 && validinputs 3188 && validinputs 3183 && bash recovery-support/restore-alp3188.sh;then hold=1;fi
if validinputs 3201 && bash recovery-support/restore-geometry3201.sh;then geo=1;fi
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
if test "$alp" = 1 && test "$crc" = 1 && test -f studies/3195/out/qualification.exit && test "$(cat studies/3195/out/qualification.exit)" = 0;then dependent 3199 run-3199-after-3195.sh;fi
if test "$geo" = 1;then ref 3202 '^TestBacklogNativeGeoSemantic3202$';fi
if test "$hold" = 1;then
 ref 3203 '^TestBacklogNativeALPHoldout3203$'
 if test -f studies/3183/out/qualification.exit && test "$(cat studies/3183/out/qualification.exit)" = 0 && test -f studies/3203/out/qualification.exit && test "$(cat studies/3203/out/qualification.exit)" = 0;then dependent 3204 run-3204-after-3183.sh;fi
fi
if test "$geo" = 1 && test -f studies/3202/out/qualification.exit && test "$(cat studies/3202/out/qualification.exit)" = 0 && bash recovery-support/restore-geometry3174.sh && bash recovery-support/restore-cog3062.sh && bash recovery-support/restore-geoparquet3118.sh && bash recovery-support/restore-geodim3122.sh && validinputs 3153 && validinputs 3155 && validinputs 3156 && validinputs 3172 && validinputs 3120 && validinputs 3118 && validinputs 3174;then validinputs 3207 && dependent 3208 run-3208-after-3202.sh;fi
