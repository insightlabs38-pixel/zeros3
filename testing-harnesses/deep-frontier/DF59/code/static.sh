#!/bin/sh
# DF59 static checks (repository root). usage: S=scratch testing-harnesses/deep-frontier/DF59/code/static.sh > .../DF59/raw/static.txt
S=${S:-/tmp}; BASE=da792220  # DF58 close
echo "# DF59 static checks $(date -u +%FT%TZ) at $(git rev-parse HEAD)"
echo "go: $(go version)"
for f in zeros3.go zeros3_df59_test.go zeros3_df59_bench_test.go; do echo "$f sha256: $(sha256sum $f | cut -d' ' -f1)"; done
echo "== gofmt -l (root *.go)"; gofmt -l *.go; echo "exit $?"
echo "== go vet ."; go vet .; echo "exit $?"
echo "== imports of zeros3.go (non-stdlib = dot in first path element)"
echo "non-stdlib count: $(go list -f '{{join .Imports "\n"}}' zeros3.go | awk -F/ '$1 ~ /\./' | wc -l)"
mkdir -p $S/df58z && git show $BASE:zeros3.go > $S/df58z/zeros3.go && cp go.mod $S/df58z/
go list -f '{{join .Imports "\n"}}' zeros3.go | sort > $S/a.txt; (cd $S/df58z && go list -f '{{join .Imports "\n"}}' zeros3.go) | sort > $S/b.txt
echo "imports added vs DF58: [$(comm -23 $S/a.txt $S/b.txt | tr '\n' ' ')] removed: [$(comm -13 $S/a.txt $S/b.txt | tr '\n' ' ')]"
echo "== cgo"; grep -c '^import "C"' zeros3.go
echo "== go.mod require lines: $(grep -c require go.mod)"
for t in linux/amd64 linux/arm64 darwin/arm64 windows/amd64 linux/386; do
  a=$(CGO_ENABLED=0 GOOS=${t%/*} GOARCH=${t#*/} go build -trimpath -o $S/df59-bin zeros3.go 2>&1 | grep -v '^#' | head -1)
  b=$(cd $S/df58z && CGO_ENABLED=0 GOOS=${t%/*} GOARCH=${t#*/} go build -trimpath -o $S/df58-bin zeros3.go 2>&1 | grep -v '^#' | head -1)
  echo "standalone $t: DF59 ${a:-OK} | DF58 ${b:-OK}"
done
echo "== scripts/reproducible_build.sh"; scripts/reproducible_build.sh; echo "exit $?"
echo "== source map"; (cd testing-harnesses && go run ./harness/toc_check -file ../zeros3.go && go run ./harness/toc_check -file ../zeros3_test.go); echo "exit $?"
echo "== producer identity"; go test -count 1 -run 'TestDF45ProducerIdentity$' . 2>&1 | tail -1
echo "== scripts/check_identity.sh $BASE (DF59 range)"; scripts/check_identity.sh $BASE; echo "exit $?"
echo "commits in range: $(git rev-list --count $BASE..HEAD); authors/committers: $(git log --format='%an <%ae>|%cn <%ce>' $BASE..HEAD | sort -u | tr '\n' ' ')"
echo "trailer lines in range: $(git log --format=%B $BASE..HEAD | grep -ci 'co-authored\|signed-off\|claude-session')"
