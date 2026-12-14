#!/bin/bash
# Use --status for a read-only checkpoint. --run executes only unfinished
# Usage: bash testing-harnesses/audits/dot/run-tools/resume-df9596-multipart.sh --status (from repo root in the native audit tree).
# stages; their own native lock and phase fingerprints prevent repetition.
set -euo pipefail
cd "$(dirname "$0")/.."
stages=(ma3215 ma3217 ma3218 ma3219 ma3220 ma3221 ma3223 ma3224 ma3225 ma3226 ma3227 ma3228 ma3229 ma3230 ma3231 ma3232 ma3233 ma3234 ma3235 ma3236 ma3237 ma3238 ma3239 ma3240 ma3241 ma3242 ma3243 ma3244 ma3245 ma3246 ma3247 ma3248 ma3249 ma3250 ma3251 ma3252 ma3253 ma3254 ma3255 ma3256 ma3257 ma3258 ma3259 ma3260 ma3261 ma3262 ma3263 ma3264 ma3265 ma3266 ma3267 ma3268 ma3269 ma3270 ma3271 ma3272 ma3273 ma3274 ma3275 ma3276 ma3277 ma3278 lr891 ma3279 ma3280 ma3281)
case "${1:---status}" in
 --status)
  for s in "${stages[@]}"; do
   if [ -f "$s/run.exit" ] && [ "$(cat "$s/run.exit")" = 0 ];then mode=complete
   elif compgen -G "$s/raw/*.attempt.*" >/dev/null;then mode=unfinished-with-attempt
   else mode=not-started;fi
   printf '%s %s\n' "$s" "$mode"
   find "$s/raw" -maxdepth 1 -type f -name '*.sha256' -printf '  %f\n'|sort
  done ;;
 --run)
  exec 8>resume-df9596-multipart.lock
  flock -n 8 || { echo "A durable multipart resume is already running" >&2;exit 0; }
  bad=0
  for s in "${stages[@]}"; do
   if [ -f "$s/run.exit" ] && [ "$(cat "$s/run.exit")" = 0 ];then continue;fi
   # One failed experiment must not block independent later stages.
   if ! bash "$s/run.sh";then echo "Unfinished: $s" >&2;bad=1;fi
  done
  exit "$bad" ;;
 *) echo "Use --status or --run" >&2;exit 2;;
esac
