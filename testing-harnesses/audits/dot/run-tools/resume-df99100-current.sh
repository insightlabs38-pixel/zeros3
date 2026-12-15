#!/bin/bash
# A fresh DF99/100 checkout need not rerun older complete audit batches.
set -euo pipefail
cd "$(dirname "$0")/.."
stages=(ma3306 ma3307 ma3308 lr902 ma3309 ma3310 ma3311 ma3312 ma3314 ma3315 ma3316 ma3317 ma3318 ma3319 ma3320 ma3321 ma3322 ma3323 ma3324 ma3325 ma3326 ma3327 lr904 lr905 ma3328 ma3329 ma3330 lr906 ma3331 ma3332 lr907 ma3333 lr908)
case "${1:---status}" in
--status)
 for s in "${stages[@]}";do
    if [[ -f "$s/run.exit" && "$(cat "$s/run.exit")" == 0 ]];then status=complete
    elif compgen -G "$s/raw/*.attempt.*" >/dev/null;then status=unfinished-with-attempt
    else status=not-started;fi
    printf '%s %s\n' "$s" "$status"
 done;;
--run)
 exec 8>resume-df99100-current.lock
 flock -n 8 || { echo "DF99/100 resume already running";exit 0; }
 bash run-tools/bootstrap-df103-go.sh
 if [[ ! -f ma3306/upstream/zeros3.go ||
       "$(git hash-object ma3306/upstream/zeros3.go)" != be277f7dbbd5c1720a7eabbebb97b1e6712ebdf9 ]];then
    python3 ma3306/hydrate.py
 fi
 if [[ ! -x ma2567/tmp/official-updater ]];then
    (
     exec 7>native-stage-0329.lock; flock -w 7200 7
     d="$(dirname "$PWD")";p="$PWD"
     export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOFLAGS="-p=1 -buildvcs=false"
     mkdir -p ma2567/tmp
     cd ma3306/upstream
     go test -c -o "$p/ma2567/tmp/official-updater"
     "$p/ma2567/tmp/official-updater" -test.list '^TestDF45ProducerIdentity$' | grep -qx TestDF45ProducerIdentity
    )
 fi
 failures=0
 for s in "${stages[@]}";do
    if [[ -f "$s/run.exit" && "$(cat "$s/run.exit")" == 0 ]];then continue;fi
    printf 'Resume %s at %s\n' "$s" "$(date -u +%FT%TZ)"
    if ! bash "$s/run.sh";then printf 'Unfinished: %s\n' "$s" >&2;failures=1;fi
 done
 exit "$failures";;
*) echo "Use --status or --run" >&2;exit 2;;
esac
