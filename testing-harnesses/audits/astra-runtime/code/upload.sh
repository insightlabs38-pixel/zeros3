#!/bin/bash
# One clean loopback process per cell. Digest policy, persistence and
# publication unchanged. The last GET may drain after the PUT interval.
set -euo pipefail
unset ZEROS3_INGEST_ABLATE ZEROS3_G1_RETIRE_ALL ZEROS3_PIPE_WORKERS PROFILE
[[ $("$1" -test.list '^TestAstraUpload$') == TestAstraUpload ]]
run(){
  export PAYLOAD=$1 UPLOAD=$2
  shift 2
  for arm in "$@"; do
    unset ZEROS3_INGEST_ABLATE
    case "$arm" in
      serial) export ZEROS3_INGEST_ABLATE=nopipe ;;
      slots) export ZEROS3_INGEST_ABLATE=pipeslots=4 ;;
      base) ;;
      *) exit 2 ;;
    esac
    echo "arm=$arm"
    "$bin" -test.run '^TestAstraUpload$'
  done
}
bin=$1
case "$2" in
 fresh) run fresh 1/1/96 base serial serial base
        run fresh 8/1/20 serial base base serial ;;
 wide) run fresh 1/4/96 base slots serial serial slots base
       run fresh 8/4/20 serial base slots slots base serial ;;
 dedup) run repeat 8/4/20 base serial slots slots serial base ;;
 mixed) run mixed 4/2/40 serial base slots slots base serial ;;
 held) run source 3/3/48 slots serial base base serial slots ;;
 profile)
  d=$(mktemp -d "${TMPDIR:?}/ingest.XXXXXX")
  PAYLOAD=fresh UPLOAD=8/1/24 PROFILE=$d/cpu "$bin" -test.run '^TestAstraUpload$' -test.memprofile "$d/heap" -test.memprofilerate 32768
  go tool pprof -top -nodecount=20 "$bin" "$d/cpu"
  go tool pprof -top -cum -nodecount=18 -ignore 'net/http|internal/poll' "$bin" "$d/cpu"
  go tool pprof -top -alloc_space -focus 'ingest|handlePutObject|PutObjectStream' -nodecount=20 "$bin" "$d/heap" ;;
 *) exit 2 ;;
esac
