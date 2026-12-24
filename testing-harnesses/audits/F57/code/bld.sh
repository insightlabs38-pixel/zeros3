#!/bin/bash
# bld.sh NAME ZEROS3.GO: builds the F57 lab against one engine source into $S/bin/lab-NAME and the CLI into $S/bin/zeros3-NAME
# (S: scratch directory). Modelled on DF159's bld.sh: only the engine file, go.mod, the lab and two test helpers.
set -e; d=$S/b/$1; rm -rf $d; mkdir -p $d $S/bin; h=$(cd $(dirname $0)/../../../.. && pwd); src=$(cd $(dirname $2) && pwd)/$(basename $2)
cp $src $d/zeros3.go; cp $(dirname $src)/go.mod $d/; cp $(dirname $0)/zeros3_f57lab_test.go.txt $d/zeros3_f57lab_test.go
{ printf 'package main\nimport ("bytes"; "testing")\nfunc mustOK(t testing.TB, err error) { t.Helper(); if err != nil { t.Fatal(err) } }\nvar _ = bytes.NewReader\n'
  sed -n '/^func (s \*Store) PutObject(/,/^}/p; /^func (s \*Store) PutObjectChecked(/,/^}/p' $(dirname $src)/zeros3_test.go; } > $d/ok_test.go
cd $d && go test -vet=off -tags f57lab -c -o $S/bin/lab-$1 . && go build -o $S/bin/zeros3-$1 .
git -C $(dirname $src) hash-object zeros3.go > $S/bin/lab-$1.blob 2>/dev/null || sha1sum $src > $S/bin/lab-$1.blob
