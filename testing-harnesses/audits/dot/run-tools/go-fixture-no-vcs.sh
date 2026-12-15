# Source after pinning PATH to the intended Go toolchain. Only compiler
# build commands lack VCS stamping. Fixture helpers clear GOFLAGS.
audit_go_fixture_novcs() {
    local wrapper_dir=${1:?wrapper directory required}
    AUDIT_REAL_GO=$(command -v go)
    export AUDIT_REAL_GO
    mkdir -p -- "$wrapper_dir"
    cat >"$wrapper_dir/go" <<'SH'
#!/bin/bash
set -eu
if [[ ${1:-} == build ]];then
    shift
    exec "${AUDIT_REAL_GO:?}" build -buildvcs=false "$@"
fi
exec "${AUDIT_REAL_GO:?}" "$@"
SH
    cat >"$wrapper_dir/audit-test-exec" <<'SH'
#!/bin/bash
set -eu
# go test prepends GOROOT/bin; restore the explicit fixture compiler
# launcher before invoking the untouched test binary.
export PATH="$(dirname "$0"):$PATH"
exec "$@"
SH
    chmod 700 "$wrapper_dir/go" "$wrapper_dir/audit-test-exec"
    export AUDIT_GO_FIXTURE_EXEC="$wrapper_dir/audit-test-exec"
    export PATH="$wrapper_dir:$PATH"
}
