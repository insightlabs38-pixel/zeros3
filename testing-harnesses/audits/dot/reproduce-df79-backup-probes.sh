#!/usr/bin/env bash
set -euo pipefail
[[ $# == 4 ]] || { echo "usage: $0 AUDIT_DIRECTORY DF79_ENGINE SSA_TAR {capture|sparse|verify-buffer|remote-tail|inventory|adaptive}" >&2; exit 2; }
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
 verify-buffer) num=1983; test=TestMA1983VerifyCopyBuffer; export MA1983_CORPUS="$corpus" MA1983_EXT4="$work";;
 adaptive) num=1986; test=TestMA1986VerifyCopyBuffer; export MA1986_CORPUS="$corpus" MA1986_EXT4="$work";;
 remote-tail) num=1984; test=TestMA1984RemoteTailWork; export MA1984_CORPUS="$corpus";;
 inventory) num=1985; test=TestMA1985ReadInventoryWork; export MA1985_CORPUS="$corpus";;
 *) exit 2;;
esac
cp "$root/MA$num/ma${num}_test.go" .
if [[ -f "$root/MA$num/generate.py" ]]; then python3 "$root/MA$num/generate.py" zeros3.go; fi
go test -short -v -count=1 -run "^$test\$" -timeout=150s zeros3.go ma${num}_test.go
