#!/bin/sh
# DF123 independent-client panel: Core Client Profile v1 via AWS SDK Go v2,
# minio-go and the AWS CLI against a managed disposable store with the default
# synthetic credentials. Usage: panel.sh <zeros3-binary>   (aws on PATH).
set -eu
bin=$(cd "$(dirname "$1")" && pwd)/$(basename "$1")
cd "$(dirname "$0")/../../../"
go run ./profile/conformance -managed -bin "$bin" 2>&1 | grep -E 'passed=|FAIL'
