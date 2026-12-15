#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
sandbox="$(mktemp -d "${TMPDIR:-/tmp}/zeros3-resume-control.XXXXXX")"
trap 'rm -rf -- "$sandbox"' EXIT
mkdir -p "$sandbox"/{run-tools,ma3335/upstream}
cp run-tools/resume-df103-current.sh "$sandbox/run-tools/"
# This fixture tests stage scheduling, not compiler installation.
printf "true\n" >"$sandbox/run-tools/bootstrap-df103-go.sh"
cp ma3335/upstream/zeros3.go "$sandbox/ma3335/upstream/"
cd "$sandbox"
for stage in ma3335 ma3337 ma3338 ma3339 ma3340 ma3342 ma3343 ma3344 ma3345 lr910 ma3347 ma3348 ma3349 ma3352 ma3354 ma3357 ma3358 ma3359 ma3360 ma3362 ma3365 ma3366 ma3367 lr912 ma3368 ma3369 ma3370 ma3371 lr914 ma3372 lr915 ma3373 ma3374 ma3375 ma3376 ma3377;do
    mkdir -p "$stage"
    printf 'echo %s >>called; printf "0\\n" >%s/run.exit\n' "$stage" "$stage" >"$stage/run.sh"
done
cp ma3340/run.sh ma3340/succeeds
cp ma3344/run.sh ma3344/succeeds
printf 'echo ma3340 >>called; exit 7\n' >ma3340/run.sh
printf 'echo ma3344 >>called; exit 0\n' >ma3344/run.sh
if bash run-tools/resume-df103-current.sh >first.log 2>&1;then exit 71;fi
grep -Fxq 'Unfinished: ma3340' first.log
grep -Fxq 'Unfinished: ma3344' first.log
test "$(tail -1 called)" = ma3377
test "$(wc -l <called)" = 36
bash run-tools/resume-df103-current.sh --status >status.log
grep -Fxq 'lr910 complete' status.log
grep -Fxq 'ma3344 pending' status.log
mv ma3340/succeeds ma3340/run.sh
mv ma3344/succeeds ma3344/run.sh
bash run-tools/resume-df103-current.sh >retry.log 2>&1
test "$(wc -l <called)" = 38
test "$(tail -2 called | xargs)" = 'ma3340 ma3344'
printf 'Exact DF103 launcher: unfinished stages did not block later work; retry ran only those two.\n'
