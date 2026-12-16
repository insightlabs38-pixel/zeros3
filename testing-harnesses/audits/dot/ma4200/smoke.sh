#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
source ./run_phase_candidate.sh
tmp="$(mktemp -d /tmp/z3-receipt-test.XXXXXX)"
trap 'rm -rf -- "$tmp"' EXIT
CUT=none
DISPATCH=pass
mv(){
    if [[ "$CUT" != none && "${*: -1}" == "$CUT" ]];then
        return 99
    fi
    command mv "$@"
}
fixture(){
    printf 'run\n' >>"$COUNT"
    if [[ "$DISPATCH" == failing ]];then printf 'simulated failing result\n';return 7;fi
    if [[ "$DISPATCH" == empty ]];then printf 'testing: warning: no tests to run\n';return 0;fi
    printf 'verified test bytes\n'
}
count(){
    test "$(wc -l <"$COUNT")" -eq "$1"
}
prepare(){
    local id="$1"
    LOG="$tmp/file with spaces $id.log"
    COUNT="$tmp/counts-$id"
    MARK="$LOG.focus.sha256"
    PEND="$MARK.pending"
    AUDIT_INPUT_KEY=test-$id
    CUT=none
    DISPATCH=pass
}
prepare before_pending
CUT="$PEND"
if run_phase focus "$LOG" fixture;then exit 1;fi
CUT=none
run_phase focus "$LOG" fixture
count 2

prepare before_log
CUT="$LOG"
if run_phase focus "$LOG" fixture;then exit 1;fi
CUT=none
run_phase focus "$LOG" fixture
count 1
run_phase focus "$LOG" fixture
count 1

prepare before_marker
CUT="$MARK"
if run_phase focus "$LOG" fixture;then exit 1;fi
CUT=none
run_phase focus "$LOG" fixture
count 1

prepare corrupted
CUT="$LOG"
if run_phase focus "$LOG" fixture;then exit 1;fi
printf 'tampered bytes\n' >>"$LOG".focus.attempt.*
CUT=none
run_phase focus "$LOG" fixture
count 2

prepare changed_input
CUT="$MARK"
if run_phase focus "$LOG" fixture;then exit 1;fi
AUDIT_INPUT_KEY=changed
CUT=none
run_phase focus "$LOG" fixture
count 2

prepare actually_failed
DISPATCH=failing
if run_phase focus "$LOG" fixture;then exit 1;else test "$?" -eq 7;fi
test ! -e "$PEND"
DISPATCH=pass
run_phase focus "$LOG" fixture
count 2

prepare no_tests
DISPATCH=empty
if run_phase focus "$LOG" fixture;then exit 1;else test "$?" -eq 3;fi
test ! -e "$PEND"
DISPATCH=pass
run_phase focus "$LOG" fixture
count 2

prepare distinct_command
CUT="$MARK"
if run_phase focus "$LOG" fixture oldargs;then exit 1;fi
CUT=none
run_phase focus "$LOG" fixture newargs
count 2
prepare executable
CUT="$LOG.linux-amd64.sha256"
if run_phase linux-amd64 "$LOG" fixture;then exit 1;fi
test ! -e "$CUT.pending"
CUT=none
run_phase linux-amd64 "$LOG" fixture
count 2
for into in log marker; do
    prepare "killed-$into"
    if [[ "$into" == log ]]; then CUT="$LOG"; else CUT="$MARK"; fi
    pid=
    (
        mv(){
            if [[ "${*: -1}" == "$CUT" ]];then
                kill -KILL "$BASHPID"
            fi
            command mv "$@"
        }
        run_phase focus "$LOG" fixture
    ) &
    pid=$!
    if wait "$pid" 2>/dev/null;then exit 1;else test "$?" -eq 137;fi
    CUT=none
    run_phase focus "$LOG" fixture
    count 1
done
printf 'MA4200 exact: eleven receipt recovery and refusal cases\n'  
