#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
exec 8>resume-df103-current.lock;flock -w 3200 8
exec 9>native-stage-0329.lock;flock -w 3200 9
test "$(git hash-object owner-df123124/upstream/zeros3.go)" = 9ad1f5781e42094dc7573beacee8df0a469fac7a
test ! -f ma5006/run.exit || exit 0
grep -qx 0 ma4798/run.exit
out="$PWD/ma5006"
stockwant="$(cat ma4798/raw/stock-binary.log.stock-binary-artifact.sha256)"
[[ "$stockwant" =~ ^[0-9a-f]{64}$ ]]
mkdir -p "$out"/{raw,stores}
findmnt -n -f -o FSTYPE -T "$out/stores" >"$out/raw/storage-fstype.txt"
grep -qx ext4 "$out/raw/storage-fstype.txt"
t="$(mktemp -d /tmp/zs-stock-cli-merge.XXXXXX)"
trap 'rm -rf -- "$t"' EXIT
gzip -dc ma4798/tmp/stock.gz >"$t/stock"
test "$(sha256sum "$t/stock"|cut -d' ' -f1)" = "$stockwant"
chmod 0700 "$t/stock"
printf '%s\n' "$stockwant" > "$out/raw/reused-stock-amd64.sha256"
export AUDIT_INPUT_KEY="pristine-stock=$stockwant;$(sha256sum ma5006/check.py owner-df123124/manifest.json)"
. ./run-tools/run_phase.sh
(run_phase live-cli "$out/raw/live-cli.log" python3 "$out/check.py" "$t/stock" "$out/stores")
printf '0\n' >"$out/run.exit"
