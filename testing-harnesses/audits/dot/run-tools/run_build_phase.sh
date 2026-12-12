#!/usr/bin/env bash
# Source after run_phase.sh. Build is a pass/fail gate, not the artifact export.
# AUDIT_INPUT_KEY must cover source, toolchain, flags, and build inputs. The
# destination lives in disposable AUDIT_BUILD_TMP and is not a build input.
_audit_linux_compile_v1() {
    local arch="${1:?architecture}"
    [[ "$arch" == amd64 || "$arch" == arm64 ]] || return 2
    test -d "${AUDIT_BUILD_TMP:?private build output directory is required}" || return
    env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "$AUDIT_BUILD_TMP/zeros3-$arch" .
}
audit_linux_build_phase() {
    local arch="${1:?architecture}" log="${2:?phase log}"
    run_phase "linux-$arch-v1" "$log" _audit_linux_compile_v1 "$arch"
}
