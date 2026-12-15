#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
stages=(ma3335 ma3337 ma3338 ma3339 ma3340 ma3342 ma3343 ma3344 ma3345 lr910 ma3347 ma3348 ma3349 ma3352 ma3354 ma3357 ma3358 ma3359 ma3360 ma3362 ma3365 ma3366 ma3367 lr912 ma3368 ma3369 ma3370 ma3371 lr914 ma3372 lr915 ma3373 ma3374 ma3375 ma3376 ma3377 ma3378 ma3379 ma3380 ma3381 ma3382 ma3383 ma3384 ma3385 ma3386 ma3388 ma3389 ma3390 ma3391 ma3392 ma3393 ma3394 ma3396 ma3397 ma3398 ma3399 ma3400 ma3401 ma3402 ma3403)
done_stage() { [[ -f "$1/run.exit" && "$(cat "$1/run.exit")" == 0 ]] && { [[ "$1" != ma3390 ]] || [[ -f "$1/pricing.exit" && "$(cat "$1/pricing.exit")" == 0 ]]; }; }
case "${1:---run}" in
--status)
    for stage in "${stages[@]}";do
        if done_stage "$stage";then status=complete
        elif compgen -G "$stage/raw/*.attempt.*" >/dev/null;then status=unfinished-with-attempt
        else status=pending;fi
        printf '%s %s\n' "$stage" "$status"
    done
    exit 0;;
--run) ;;
*) echo "Use --status or --run" >&2;exit 2;;
esac
exec 8>resume-df103-current.lock
flock -n 8 || { echo "DF103 resume already running"; exit 0; }
bash run-tools/bootstrap-df103-go.sh
if [[ ! -f ma3335/upstream/zeros3.go || "$(git hash-object ma3335/upstream/zeros3.go)" != cb73ae26516bdb211defa9fbf6a6aaee7f7b907b ]];then
    python3 ma3335/hydrate.py
fi
failures=0
for stage in "${stages[@]}";do
    if done_stage "$stage";then continue;fi
    printf 'Resume %s at %s\n' "$stage" "$(date -u +%FT%TZ)"
    if ! bash "$stage/run.sh" || ! done_stage "$stage"; then
        printf 'Unfinished: %s\n' "$stage" >&2
        failures=1
    fi
done
exit "$failures"
