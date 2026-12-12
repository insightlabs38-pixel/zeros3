#!/usr/bin/env bash
set -euo pipefail
[[ $# == 4 ]] || { echo "usage: $0 AUDIT_DIRECTORY DF79_ENGINE SSA_TAR {capture|sparse}" >&2; exit 2; }
root="$(realpath "$1")"; engine="$(realpath "$2")"; corpus="$(realpath "$3")"; mode="$4"
[[ "$(go version)" == 'go version go1.27.0 linux/'* ]] || exit 2
[[ "$(git hash-object "$engine")" == 5823528b8c2670ef6a7b602fae92f91b3bad5fd9 ]] || exit 2
[[ "$(sha256sum "$corpus" | cut -d' ' -f1)" == 78d996941eadb82d401806c5692cc4849f287c6d7ef2250dca6afd94ed43bef9 ]] || exit 2
# Run from a writable ext4 directory; t.TempDir may be tmpfs.
work="$(mktemp -d "$PWD/zero-backup-probe.XXXXXX")"; trap 'rm -rf -- "$work"' EXIT
cp "$engine" "$work/zeros3.go"
export GOTOOLCHAIN=local GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
cd "$work"
case "$mode" in
 capture) num=1980; test=TestMA1980BackupCaptureWorkspace; export MA1980_CORPUS="$corpus";;
 sparse) num=1981; test=TestMA1981BackupVerifySparse; export MA1981_CORPUS="$corpus" MA1981_EXT4="$work";;
 *) exit 2;;
esac
cp "$root/MA$num/ma${num}_test.go" .
python3 "$root/MA$num/generate.py" zeros3.go
go test -short -v -count=1 -run "^$test\$" -timeout=150s zeros3.go ma${num}_test.go
