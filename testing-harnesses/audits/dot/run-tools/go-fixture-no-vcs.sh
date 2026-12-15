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
    chmod 700 "$wrapper_dir/go"
    export PATH="$wrapper_dir:$PATH"
}
