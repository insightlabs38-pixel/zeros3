#!/bin/bash
set -euo pipefail
source "$1"
tmp="$(mktemp -d /tmp/ma4214-receipt.XXXXXX)"
trap 'rm -rf -- "$tmp"' EXIT
mv(){
    if [[ "$cut" != none && "${*: -1}" == "$cut" ]];then
        if [[ "$kill" == yes ]];then builtin kill -KILL "$BASHPID";fi
        return 99
    fi
    command mv "$@"
}
fixture(){
    printf 'run\n' >>"$countfile"
    if [[ "$mode" != missing ]];then
        printf '#!/bin/bash\nprintf "fixture %s\\n"\n' "${AUDIT_INPUT_KEY}" >"$out.fresh"
        chmod +x "$out.fresh"
        command mv "$out.fresh" "$out"
    fi
    printf 'compiler log %s\n' "$AUDIT_INPUT_KEY"
    if [[ "$mode" == failing ]];then return 7;fi
}
prepare(){
    AUDIT_INPUT_KEY="$1"; countfile="$tmp/$1 count"
    log="$tmp/$1 output.log"; out="$tmp/$1 out"; mark="$log.build.sha256"
    proof="$log.build-artifact.sha256"; unlock="$mark.executable-pending"
    cut=none; kill=no; mode=pass
}
count(){ test "$(wc -l <"$countfile")" = "$1"; }
run(){ run_executable_phase build "$log" "$out" fixture; }
donecut(){
    kill=yes
    if (run) 2>"$tmp/killstderr";then exit 1;else test "$?" = 137;fi
    cut=none;kill=no
}
for where in log proof mark;do
    prepare "kill-$where"
    cut="${!where}"
    donecut
    run
    count 1
    run
    count 1
done
prepare before_pending
cut="$unlock"
donecut
run
count 2

prepare artifact_damaged
cut="$mark";donecut
printf 'damaged\n' >>"$out"
run
count 2

prepare changed
cut="$mark";donecut
AUDIT_INPUT_KEY=revised
run
count 2

prepare false_success
printf '#!/bin/bash\nexit 0\n' >"$out";chmod +x "$out"
mode=missing
if run;then exit 1;else test "$?" = 1;fi
test ! -e "$unlock" && test ! -e "$mark"

prepare failing
mode=failing
if run;then exit 1;else test "$?" = 7;fi
test ! -e "$unlock" && test ! -e "$mark"

prepare absent
cut="$mark";donecut
rm "$out"
run
count 2

prepare old_marker
fixture >"$log"
s="$(sha256sum "$log")";h="$(sha256sum "$out")"
fp="$(printf '%s\0' "$AUDIT_INPUT_KEY" build fixture|sha256sum)"
printf '%s %s\n' "${fp%% *}" "${s%% *}" >"$mark"
printf '%s\n' "${h%% *}" >"$proof"
run
count 1
printf '10 controlled executable recovery cases passed\n'
