#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3689/out/qualification.exit;then exit 0;fi
test "$(cat studies/3546/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/nar-git3689.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3546/out/candidate.patch)
blob=$(git hash-object "$w/zeros3.go");test "$blob" = a795b8c288737f04745e97a85c1142dccd8d29d9
bash recovery-support/restore-nar3543.sh
if ! test -f "$base/zs-nix-ca3686/executable.nar";then
 bash recovery-support/restore-nix-cache3550.sh
 python studies/3555/producer.py "$base" >"$w/diamond.json";cmp studies/3555/out/result.json "$w/diamond.json"
 python studies/3563/reference.py "$base" >"$w/ca.json";cmp studies/3563/out/result.json "$w/ca.json"
 python studies/3686/producer.py "$base" >"$w/canonical.json";cmp studies/3686/out/result.json "$w/canonical.json"
fi
python studies/3688/reference.py "$base" >"$w/result.json";cmp studies/3688/out/result.json "$w/result.json"
d="$base/zs-nar3543";env LD_LIBRARY_PATH="$d/root/usr/lib/x86_64-linux-gnu:$d/root/usr/lib/nix" NIX_STORE_DIR="$d/store" NIX_STATE_DIR="$d/state" NIX_LOG_DIR="$d/log" NIX_CONFIG=$'experimental-features = nix-command git-hashing\nsubstituters =\nbuild-users-group =\n' "$d/root/usr/bin/nix-store" --dump "$base/zs-nix-git3688-mode" >"$base/zs-nix-git3688-mode.nar"
test "$(sha256sum "$base/zs-nix-git3688-mode.nar"|cut -d' ' -f1)" = 8229d51f07bbf3dd35ce02541cc83cf7270fbbd49eb8d539244b7e2cdf1d8b76
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/3689 '^TestBacklogNativeNARGitIdentity3689$' owner_helpers1467_test.go studies/3689/out
