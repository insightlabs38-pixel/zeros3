#!/usr/bin/env bash
# DF55 static checks (repository root): prints a receipt.
set -u
echo "# DF55 static checks $(date -u +%FT%TZ) at $(git rev-parse HEAD)"
echo "go: $(go version)"
for f in zeros3.go zeros3_df55_test.go zeros3_df55_remote_test.go zeros3_df55_scan_test.go; do echo "$f sha256: $(sha256sum $f | cut -d' ' -f1)"; done
echo "== gofmt -l (root *.go)"; gofmt -l *.go; echo "exit $?"
echo "== go vet ."; go vet . ; echo "exit $?"
echo "== imports of zeros3.go (non-stdlib)"; go list -f '{{join .Imports "\n"}}' zeros3.go | awk -F/ '$1 ~ /\./' | wc -l
t=$(mktemp -d); git show cab7cb4d:zeros3.go > $t/zeros3.go; cp go.mod $t/; echo "new imports vs DF54: $(comm -13 <(cd $t && go list -f '{{join .Imports "\n"}}' zeros3.go | sort) <(go list -f '{{join .Imports "\n"}}' zeros3.go | sort) | tr '\n' ' ')(end)"; rm -rf $t
echo "== cgo"; grep -c '^import "C"' zeros3.go
echo "== go.mod"; cat go.mod; echo "require lines: $(grep -c '^require' go.mod)"
echo "== CGO_ENABLED=0 go build -trimpath zeros3.go"; CGO_ENABLED=0 go build -trimpath -o /tmp/df55-static-zeros3 zeros3.go; echo "exit $?"; sha256sum /tmp/df55-static-zeros3 | cut -d' ' -f1; rm -f /tmp/df55-static-zeros3
echo "== scripts/reproducible_build.sh"; scripts/reproducible_build.sh 2>&1 | tail -4
echo "== source maps"; (cd testing-harnesses && go run ./harness/toc_check -file ../zeros3.go && go run ./harness/toc_check -file ../zeros3_test.go)
echo "== identity (cab7cb4d..HEAD)"; scripts/check_identity.sh cab7cb4d; echo "exit $?"; echo "commits: $(git rev-list --count cab7cb4d..HEAD)"
