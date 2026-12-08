#!/usr/bin/env bash
set -euo pipefail
# Usage: rebuild-tier-composite.sh EXACT-MA611-SCRATCH AUDIT-DOT-DIR GUARD-BINARY
# Run with repository-pinned Go 1.27.0. The scratch source will be modified.
work=$(realpath "$1");audit=$(realpath "$2");guard=$(realpath "$3")
cd "$work"
test -x "$guard";test -f restore_identity_test.go
test "$(go version | awk '{print $3}')" = go1.27.0
check(){ printf '%s  zeros3.go\n' "$1"|sha256sum -c; }
check 9b774d0e1465565e78b5880bcd1f0ec6a31354227e4cb375aaeea4145a72f780
git apply --no-index "$audit/MA616/ma616-offline-binary-tier-observer.patch"
check 53955c91d0720bee65cb5e96fe4fe24faad898ef0be6aa0d83107635cadae362
ZEROS3_PRODUCER_UPDATE=1 "$guard" -test.run '^TestDF45ProducerIdentity$' -test.count=1
check 028c0dd632c51553318d96ba48f983597ebf06c459f79b83bde294bbe7c01771
git apply --no-index "$audit/MA618/ma618-thin-dry-run.patch"
check 898cfc896cfa08adf241ee5cd3d2bf5670f30d39e083d439e69ce51c1703fa5e
ZEROS3_PRODUCER_UPDATE=1 "$guard" -test.run '^TestDF45ProducerIdentity$' -test.count=1
check c91cb6adcb1e4b09956257f31d74c1bc6c9637f5bfa9592c1f716e960783b803
env -u ZEROS3_PRODUCER_UPDATE go test -run '^TestDF45ProducerIdentity$' -count=1 zeros3.go restore_identity_test.go
