#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
. ./run-tools/run_phase.sh
. ./run-tools/run-stamp-guard.sh
tmp="$(mktemp -d)";trap 'rm -rf -- "$tmp"' EXIT
cd "$tmp"
export AUDIT_INPUT_KEY=candidate-v1
printf 'alpha\n' >base.go
cat >stamp <<'FAKE'
#!/bin/bash
set -e
printf '%s\n' "$2" >> "$1"
printf '%s\n' "$2" >> invocations
FAKE
chmod +x stamp
run_stamp_guard base.go zeros3.go stamp.log engine.blob ./stamp zeros3.go first
test "$(wc -l <invocations)" = 1
run_stamp_guard base.go zeros3.go stamp.log engine.blob ./stamp zeros3.go first
test "$(wc -l <invocations)" = 1
printf 'beta\n' >base.go
run_stamp_guard base.go zeros3.go stamp.log engine.blob ./stamp zeros3.go first
test "$(wc -l <invocations)" = 2
grep -q '^beta$' zeros3.go
run_stamp_guard base.go zeros3.go stamp.log engine.blob ./stamp zeros3.go second
test "$(wc -l <invocations)" = 3
printf 'wrong\n' >>stamp.log
run_stamp_guard base.go zeros3.go stamp.log engine.blob ./stamp zeros3.go second
test "$(wc -l <invocations)" = 4
printf 'wrong\n' >>zeros3.go
run_stamp_guard base.go zeros3.go stamp.log engine.blob ./stamp zeros3.go second
test "$(wc -l <invocations)" = 5
sed -i 's/^./x/' stamp.log.stamp.sha256
run_stamp_guard base.go zeros3.go stamp.log engine.blob ./stamp zeros3.go second
test "$(wc -l <invocations)" = 6
git hash-object zeros3.go | cmp - engine.blob
printf 'Verified unchanged reuse, precursor/argument changes, and tamper recovery.\n'
