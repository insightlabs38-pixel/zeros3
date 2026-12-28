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
for r in json.load(open('recovery-support/active-inputs-20261228T2136.json'))['rows']:
 if not r['local'].startswith('studies/'+n+'/'):continue
 p=pathlib.Path(r['local'])
 if not p.is_file():print('missing exact',p,r['remote']);sys.exit(1)
 b=p.read_bytes();h=hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()
 if h!=r['sha']:print('mismatched input; check superseding checkpoint',p,r['remote']);sys.exit(1)
PY
}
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
if validinputs 3265 && test "$(cat studies/3262/out/qualification.exit)" = 0 && test "$(cat studies/3262/out/external.exit)" = 0 && bash recovery-support/restore-geo-metadata3261.sh;then
 if prepare 3265;then bash recovery-support/qualify-independent-large-holdout-20261228.sh "$source" "$blob" studies/3265 '^TestBacklogIncumbentParquetGeoMetadata3265$' producer_guard235_test.go owner_helpers1467_test.go studies/3265/out || true;fi
 if test "$(cat studies/3265/out/qualification.exit)" = 0 && ! test -f studies/3265/out/external.exit;then python -P studies/3265/external-check.py "$base" > studies/3265/out/external.json 2> studies/3265/out/external.stderr;echo $? > studies/3265/out/external.exit;fi
fi
if validinputs 3266 && validinputs 3272 && bash recovery-support/restore-pandas3266.sh && test "$(cat studies/3265/out/qualification.exit)" = 0 && test "$(cat studies/3265/out/external.exit)" = 0 && test "$(cat studies/3271/out/qualification.exit)" = 0;then dependent 3272 run-3272-after-3265.sh;fi
if validinputs 3274 && validinputs 3276 && bash recovery-support/restore-pandas-rich3274.sh && test "$(cat studies/3272/out/qualification.exit)" = 0 && test "$(cat studies/3272/out/external.exit)" = 0;then dependent 3276 run-3276-after-3272.sh
 if test "$(cat studies/3276/out/qualification.exit)" = 0 && ! test -f studies/3276/out/external.exit;then python -P studies/3276/external-check.py "$base" > studies/3276/out/external.json 2> studies/3276/out/external.stderr;echo $? > studies/3276/out/external.exit;fi
fi
if validinputs 3277 && bash recovery-support/restore-bloom3249.sh && test "$(cat studies/3256/out/qualification.exit)" = 0;then dependent 3277 run-3277-after-3256.sh;fi
if validinputs 3278 && bash recovery-support/restore-geo-metadata3261.sh && bash recovery-support/restore-pandas3266.sh;then
 ref 3278 '^TestBacklogIncumbentParquetColumnMetadata3278$'
 if test "$(cat studies/3278/out/qualification.exit)" = 0 && ! test -f studies/3278/out/external.exit;then python -P studies/3278/external-check.py "$base" > studies/3278/out/external.json 2> studies/3278/out/external.stderr;echo $? > studies/3278/out/external.exit;fi
fi
if validinputs 3282 && bash recovery-support/restore-geo-metadata3261.sh && bash recovery-support/restore-pandas3266.sh && bash recovery-support/restore-pandas-rich3274.sh;then
 ref 3282 '^TestBacklogIncumbentParquetRenameMetadata3282$'
 if test "$(cat studies/3282/out/qualification.exit)" = 0 && ! test -f studies/3282/out/external.exit;then python -P studies/3282/external-check.py "$base" > studies/3282/out/external.json 2> studies/3282/out/external.stderr;echo $? > studies/3282/out/external.exit;fi
fi
if validinputs 3283 && validinputs 3284 && bash recovery-support/restore-indexspread3283.sh;then ref 3284 '^TestBacklogIncumbentParquetIndexSpread3284$';fi
if validinputs 3285 && test "$(cat studies/3284/out/qualification.exit)" = 0 && bash recovery-support/restore-indexspread3283.sh;then
 if prepare 3285;then bash recovery-support/qualify-independent-large-holdout-20261228.sh "$source" "$blob" studies/3285 '^TestBacklogIncumbentParquetBoundedIndexWindows3285$' producer_guard235_test.go owner_helpers1467_test.go studies/3285/out || true;fi
 if test "$(cat studies/3285/out/qualification.exit)" = 0 && ! test -f studies/3285/out/external.exit;then python -P studies/3285/external-check.py "$base" > studies/3285/out/external.json 2> studies/3285/out/external.stderr;echo $? > studies/3285/out/external.exit;fi
fi
