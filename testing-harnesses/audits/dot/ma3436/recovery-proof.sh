#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
root="$PWD"
tmp="$(mktemp -d /tmp/zeros3-recover-proof.XXXXXX)"
trap 'rm -rf -- "$tmp"' EXIT
. "$root/run-tools/run_phase.sh"
cd "$tmp"
export AUDIT_INPUT_KEY='pinned recovery proof'
# Deterministic stand-in for the arch compiler; call count is independent
# of the wrapper's receipt, so impossible artifact reuse is observable.
cat >fake-build.sh <<'SH'
#!/bin/bash
set -euo pipefail
echo build >>calls
printf 'exact executable bytes\n' >build
chmod 700 build
SH
phase(){ run_executable_phase arm64 arch.log build bash fake-build.sh; }
phase
test "$(wc -l <calls)" = 1
phase
test "$(wc -l <calls)" = 1
rm build
phase
test "$(wc -l <calls)" = 2
printf 'unrelated but executable bits\n' >build
phase
test "$(wc -l <calls)" = 3
phase
test "$(wc -l <calls)" = 3
test "$(sha256sum build | cut -d' ' -f1)" = "$(cat arch.log.arm64-artifact.sha256)"
compgen -G 'arch.log.arm64.sha256.no-matching-executable.*' >/dev/null
printf 'MA3436 exact: valid reusable, missing or mismatched rebuilt once, archived original phase receipt\n'
