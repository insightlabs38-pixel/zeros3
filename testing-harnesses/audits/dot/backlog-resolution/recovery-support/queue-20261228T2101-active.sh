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
for r in json.load(open('recovery-support/active-inputs-20261228T2101.json'))['rows']:
 if not r['local'].startswith('studies/'+n+'/'):continue
 p=pathlib.Path(r['local'])
 if not p.is_file():print('missing exact',p,r['remote']);sys.exit(1)
 b=p.read_bytes();h=hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()
 if h!=r['sha']:print('mismatched input; check superseding checkpoint',p,r['remote']);sys.exit(1)
PY
}
file=0;mix=0
if validinputs 3175 && validinputs 3210 && validinputs 3211 && validinputs 3217 && validinputs 3222 && validinputs 3226 && validinputs 3227 && bash recovery-support/restore-ipc-file3228.sh;then file=1;fi
if validinputs 3236 && validinputs 3237 && validinputs 3238 && bash recovery-support/restore-ipc-mix3239.sh;then mix=1;fi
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
if test "$file" = 1 && test -f studies/3234/out/qualification.exit && test "$(cat studies/3234/out/qualification.exit)" = 0 && validinputs 2553 && validinputs 2555 && validinputs 2594 && validinputs 2600 && validinputs 3225 && validinputs 3230;then dependent 3248 run-3248-after-3234.sh;fi

if validinputs 3249 && validinputs 3251 && bash recovery-support/restore-bloom3249.sh;then ref 3252 '^TestBacklogNativeParquetBloom3252$';fi
if validinputs 3243 && validinputs 3244 && validinputs 3246 && validinputs 3249 && validinputs 3250 && bash recovery-support/restore-pq-project3246.sh && bash recovery-support/restore-bloom3249.sh && test "$(cat studies/3247/out/qualification.exit)" = 0 && test "$(cat studies/3252/out/qualification.exit)" = 0;then
 if prepare 3253;then bash recovery-support/qualify-independent-large-holdout-20261228.sh "$source" "$blob" studies/3253 '^TestBacklogNativeParquetPublicProjection3253$' producer_guard235_test.go owner_helpers1467_test.go studies/3253/out || true;fi
fi
