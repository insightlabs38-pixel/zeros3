#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
root="$PWD"
t=$(mktemp -d)
trap 'rm -rf -- "$t"' EXIT
. run-tools/run_phase.sh
# Exercise stable command fingerprints across replacement temp wrappers without
# rebuilding Go or touching persistent runner state. The test compiler records
# the explicit build option only when the fixed front end reaches the receipt.
mkdir "$t/up"
cat >"$t/up/go" <<'SH'
#!/bin/bash
set -euo pipefail
test "$1" = test && test "$2" = -exec && test -x "$3"
shift 2
AUDIT_SMOKE_GO="$(dirname "$1")/go"
export AUDIT_SMOKE_GO
exec "$1" bash -c 'exec "$AUDIT_SMOKE_GO" build fixture'
SH
# The wrapped go build needs to reach a real-program stub, not the test front end.
cat >"$t/up/actual" <<'SH'
#!/bin/bash
set -euo pipefail
test "${1:-}" = build && test "${2:-}" = -buildvcs=false && test "${3:-}" = fixture
printf 'ran\n' >>"${AUDIT_TRACE:?}"
printf '%s\n' '--- PASS: TestFixture (0.00s)'
SH
chmod 700 "$t/up/"{go,actual}
export AUDIT_TRACE="$t/invocations"
for move in first next;do
    shim="$t/$move/bin"
    export PATH="$t/up:/usr/bin:/bin"
    . "$root/run-tools/go-fixture-no-vcs.sh"
    audit_go_fixture_novcs "$shim"
    export AUDIT_REAL_GO="$t/up/actual"
    # The stock runner starts the pinned compiler. Simulate that command for
    # this shell-only smoke, while its -exec child sees the wrapper.
    cd "$t/up"
    export AUDIT_INPUT_KEY="stable-input;$(sha256sum "$shim/go" "$shim/audit-test-exec" | cut -d' ' -f1)"
    if [[ "$move" == next ]];then
        sha256sum "$t/focus.log" "$t/focus.log.focus.sha256" >"$t/before"
    fi
    # Put a dedicated short front end on PATH while preserving real Go target.
    export PATH="$t/up:$shim:/usr/bin:/bin"
    run_phase focus "$t/focus.log" bash "$root/run-tools/go-fixture-test.sh" -v
    if [[ "$move" == next ]];then sha256sum -c "$t/before" >/dev/null;fi
    rm -rf -- "$t/$move"
done
test "$(wc -l <"$AUDIT_TRACE")" = 1
printf '%s\n' 'One validated test; identical receipt reused with a new temp launcher.'
