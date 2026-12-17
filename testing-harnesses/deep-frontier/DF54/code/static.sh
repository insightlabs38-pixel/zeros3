#!/bin/sh
# DF54 static checks (repository root). usage: code/static.sh (DF54) > raw/static.txt
S=${S:-/tmp}  # scratch directory
echo "# DF54 static checks $(date -u +%FT%TZ) at $(git rev-parse HEAD)"
echo "go: $(go version)"
for f in zeros3.go zeros3_df54_test.go zeros3_df45_test.go; do echo "$f sha256: $(sha256sum $f | cut -d' ' -f1)"; done
echo "== gofmt -l (root *.go)"; gofmt -l *.go; echo "exit $?"
echo "== go vet ."; go vet .; echo "exit $?"
echo "== imports of zeros3.go (non-stdlib = contains a dot in first path element)"
n=$(go list -f '{{join .Imports "\n"}}' zeros3.go | awk -F/ '$1 ~ /\./' | wc -l); echo "non-stdlib count: $n"
echo "new imports vs DF53 (empty = none): $(mkdir -p ${S:-/tmp}/df53z && git show 8d660e0d:zeros3.go > ${S:-/tmp}/df53z/zeros3.go; go list -f '{{join .Imports " "}}' zeros3.go | tr ' ' '\n' | sort > ${S:-/tmp}/a.txt; (cd ${S:-/tmp}/df53z && go list -f '{{join .Imports " "}}' zeros3.go) | tr ' ' '\n' | sort > ${S:-/tmp}/b.txt; comm -23 ${S:-/tmp}/a.txt ${S:-/tmp}/b.txt | tr '\n' ' ')"
echo "== cgo"; grep -c '^import "C"' zeros3.go
echo "== go.mod"; cat go.mod; echo "require lines: $(grep -c require go.mod)"
echo "== CGO_ENABLED=0 go build -trimpath zeros3.go"; CGO_ENABLED=0 go build -trimpath -o ${S:-/tmp}/df54-static-bin zeros3.go; echo "exit $?"
sha256sum ${S:-/tmp}/df54-static-bin | cut -d' ' -f1; echo "size $(stat -c %s ${S:-/tmp}/df54-static-bin)"
echo "== scripts/reproducible_build.sh"; scripts/reproducible_build.sh; echo "exit $?"
echo "== source map"; (cd testing-harnesses && go run ./harness/toc_check -file ../zeros3.go && go run ./harness/toc_check -file ../zeros3_test.go); echo "exit $?"
echo "== scripts/check_identity.sh 8d660e0d (DF54 range)"; scripts/check_identity.sh 8d660e0d; echo "exit $?"
echo "commits in range: $(git rev-list --count 8d660e0d..HEAD)"
echo "trailers in range: $(git log --format=%B 8d660e0d..HEAD | grep -ci 'co-authored\|signed-off\|claude')"
