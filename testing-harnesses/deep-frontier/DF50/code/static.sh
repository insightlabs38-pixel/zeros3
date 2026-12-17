#!/bin/sh
# DF50 static checks (repository root). usage: code/static.sh > raw/static.txt
echo "# DF50 static checks $(date -u +%FT%TZ) at $(git rev-parse HEAD)"
echo "go: $(go version)"
for f in zeros3.go zeros3_df50_test.go zeros3_df45_test.go; do echo "$f sha256: $(sha256sum $f | cut -d' ' -f1)"; done
echo "== gofmt -l (root *.go)"; gofmt -l *.go; echo "exit $?"
echo "== go vet ."; go vet .; echo "exit $?"
echo "== imports of zeros3.go (non-stdlib = contains a dot in first path element)"
n=$(go list -f '{{join .Imports "\n"}}' zeros3.go | awk -F/ '$1 ~ /\./' | wc -l); echo "non-stdlib count: $n"
echo "new imports vs DF49: $(git show a43758fb:zeros3.go > /tmp/df49z.go; go list -f '{{join .Imports " "}}' zeros3.go | tr ' ' '\n' | sort > /tmp/a.txt; go list -f '{{join .Imports " "}}' /tmp/df49z.go | tr ' ' '\n' | sort > /tmp/b.txt; comm -23 /tmp/a.txt /tmp/b.txt | tr '\n' ' ')"
echo "== cgo"; grep -c '^import "C"' zeros3.go
echo "== go.mod"; cat go.mod; echo "require lines: $(grep -c require go.mod)"
echo "== CGO_ENABLED=0 go build -trimpath zeros3.go"; CGO_ENABLED=0 go build -trimpath -o /tmp/df50-static-bin zeros3.go; echo "exit $?"
sha256sum /tmp/df50-static-bin | cut -d' ' -f1; echo "size $(stat -c %s /tmp/df50-static-bin)"
echo "== scripts/reproducible_build.sh"; scripts/reproducible_build.sh; echo "exit $?"
echo "== source map"; (cd testing-harnesses && go run ./harness/toc_check -file ../zeros3.go && go run ./harness/toc_check -file ../zeros3_test.go); echo "exit $?"
echo "== scripts/check_identity.sh a43758fb (DF50 range)"; scripts/check_identity.sh a43758fb; echo "exit $?"
echo "commits in range: $(git rev-list --count a43758fb..HEAD)"
echo "trailers in range: $(git log --format=%B a43758fb..HEAD | grep -ci 'co-authored\|signed-off\|claude')"
