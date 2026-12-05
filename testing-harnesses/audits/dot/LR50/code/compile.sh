#!/usr/bin/env bash
set -euo pipefail
v=$1
cd "$(dirname "$0")/.."
cp code/parity_test.go "tmp/$v/"
cd "tmp/$v"
go test -c zeros3.go parity_test.go -o audit.test
