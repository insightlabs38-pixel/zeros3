#!/bin/bash
# build.sh NAME [REV]: engine (of REV, default the working tree) plus the DF154 labs in $S/lab/NAME, test binary $S/NAME.test. env: S R D
set -e; L=$S/lab/$1; mkdir -p $L; rm -f $L/*.go
if [ -n "$2" ]; then git -C $R show $2:zeros3.go > $L/zeros3.go; else cp $R/zeros3.go $L/; fi
cp $R/go.mod $L/; cat > $L/zeros3_help_test.go <<'G'
package main

import (
	"bytes"
	"testing"
)

func (s *Store) PutObject(bucket, key string, body []byte, contentType string, metadata map[string]string) (*objectEntry, error) {
	defer s.beginOp()()
	ing, err := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
	if err != nil {
		return nil, err
	}
	return s.commitIngested(bucket, key, ing, contentType, metadata, putCondition{})
}

func mustOK(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
G
for f in $D/*_test.go.txt; do b=$(basename $f .txt); if [ -n "$2" ] && grep -q "^// needs candidate" $f; then continue; fi; cp $f $L/$b; done
cd $L; go test -c -tags df154lab -o $S/$1.test .
