#!/bin/sh
# DF53 static checks (repository root). usage: code/static.sh > raw/static.txt
S=${S:-/tmp}  # scratch directory
echo "# DF53 static checks $(date -u +%FT%TZ) at $(git rev-parse HEAD)"
echo "go: $(go version)"
for f in zeros3.go zeros3_df53_test.go zeros3_df45_test.go; do echo "$f sha256: $(sha256sum $f | cut -d' ' -f1)"; done
echo "== gofmt -l (root *.go)"; gofmt -l *.go; echo "exit $?"
echo "== go vet ."; go vet .; echo "exit $?"
echo "== imports of zeros3.go (non-stdlib = contains a dot in first path element)"
n=$(go list -f '{{join .Imports "\n"}}' zeros3.go | awk -F/ '$1 ~ /\./' | wc -l); echo "non-stdlib count: $n"
echo "new imports vs DF52 (empty = none): $(mkdir -p ${S:-/tmp}/df52z && git show 804fa8ab:zeros3.go > ${S:-/tmp}/df52z/zeros3.go; go list -f '{{join .Imports " "}}' zeros3.go | tr ' ' '\n' | sort > ${S:-/tmp}/a.txt; (cd ${S:-/tmp}/df52z && go list -f '{{join .Imports " "}}' zeros3.go) | tr ' ' '\n' | sort > ${S:-/tmp}/b.txt; comm -23 ${S:-/tmp}/a.txt ${S:-/tmp}/b.txt | tr '\n' ' ')"
echo "== cgo"; grep -c '^import "C"' zeros3.go
echo "== go.mod"; cat go.mod; echo "require lines: $(grep -c require go.mod)"
echo "== CGO_ENABLED=0 go build -trimpath zeros3.go"; CGO_ENABLED=0 go build -trimpath -o ${S:-/tmp}/df53-static-bin zeros3.go; echo "exit $?"
sha256sum ${S:-/tmp}/df53-static-bin | cut -d' ' -f1; echo "size $(stat -c %s ${S:-/tmp}/df53-static-bin)"
echo "== scripts/reproducible_build.sh"; scripts/reproducible_build.sh; echo "exit $?"
echo "== source map"; (cd testing-harnesses && go run ./harness/toc_check -file ../zeros3.go && go run ./harness/toc_check -file ../zeros3_test.go); echo "exit $?"
echo "== scripts/check_identity.sh 804fa8ab (DF53 range)"; scripts/check_identity.sh 804fa8ab; echo "exit $?"
echo "commits in range: $(git rev-list --count 804fa8ab..HEAD)"
echo "trailers in range: $(git log --format=%B 804fa8ab..HEAD | grep -ci 'co-authored\|signed-off\|claude')"
