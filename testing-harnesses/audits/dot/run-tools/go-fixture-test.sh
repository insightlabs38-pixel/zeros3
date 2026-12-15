#!/bin/bash
set -eu
# Keep the command line fingerprint stable across fresh mktemp directories.
# The caller separately hashes this script and both generated compiler shims.
exec go test -exec "${AUDIT_GO_FIXTURE_EXEC:?source and initialize go-fixture-no-vcs.sh}" "$@"
