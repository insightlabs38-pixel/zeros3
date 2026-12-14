#!/bin/bash
# Resume only the DF97/98 frontier on a restored, attested local tree.
set -euo pipefail
cd "$(dirname "$0")/.."
stages=(ma3275 ma3276 ma3277 ma3278 lr891 ma3279 ma3280 ma3281 lr894 ma3282 ma3283 ma3284 lr897 ma3285 ma3286 ma3287 ma3288 ma3289 ma3290 ma3291 ma3292 ma3293 lr898 ma3295 ma3296 ma3297 ma3298 ma3299 lr900 ma3300 ma3301 lr901 ma3302 ma3303 ma3305 ma3306 ma3307 ma3308 lr902 ma3309 ma3310 ma3311 ma3312 ma3314 ma3315 ma3316 ma3317 ma3318 ma3319 ma3320)
case "${1:---status}" in
--status) for s in "${stages[@]}"; do
 if [[ "$s" == ma3286 && -f "$s/run.exit" && ! -f "$s/unique.exit" && ! -f "$s/raw/unique.skip" ]];then state=repeat-controls-incomplete
 elif [[ -f "$s/run.exit" && "$(cat "$s/run.exit")" == 0 ]]; then state=complete
 elif compgen -G "$s/raw/*.attempt.*" >/dev/null; then state=unfinished-with-attempt
 else state=not-started;fi
 printf '%s %s\n' "$s" "$state"
 done;;
--run)
 exec 8>resume-df9798-current.lock
 flock -n 8 || { echo "DF97/98 resume already running";exit 0; }
 failures=0
 for s in "${stages[@]}"; do
   if [[ "$s" == ma3286 && -s "$s/raw/focus.log" && ( -s "$s/raw/race.log" || -s "$s/src/zeros3.go" ) ]]; then
     if ! bash "$s/complete-older.sh"; then
       printf 'Unfinished: %s no-repeat extension\n' "$s" >&2
       failures=1
     fi
     continue
   fi
   if [[ -f "$s/run.exit" && "$(cat "$s/run.exit")" == 0 ]]; then continue; fi
   printf 'Epoch %s resume %s\n' "$(date -u +%FT%TZ)" "$s"
   if ! bash "$s/run.sh"; then printf 'Unfinished: %s\n' "$s" >&2; failures=1; fi
 done
 exit "$failures";;
*) echo 'Use --status or --run' >&2; exit 2;;
esac
