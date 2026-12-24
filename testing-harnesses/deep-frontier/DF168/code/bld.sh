#!/bin/bash
# bld.sh NAME ZEROS3.GO: builds the lab against one engine source into $S/bin/lab-NAME (S: scratch directory)
: ${S:?set S to a scratch directory}
set -e; d=$S/b/$1; rm -rf $d; mkdir -p $d $S/bin; h=$(cd $(dirname $0)/../../../.. && pwd)
cp $2 $d/zeros3.go; cp $h/go.mod $d/; cp $h/testing-harnesses/deep-frontier/DF168/code/zeros3_df168lab_test.go.txt $d/zeros3_df168lab_test.go
{ printf 'package main
import ("bytes"; "testing")
func mustOK(t testing.TB, err error) { t.Helper(); if err != nil { t.Fatal(err) } }
'
  sed -n '/^func (s \*Store) PutObject(/,/^}/p; /^func (s \*Store) PutObjectChecked(/,/^}/p' $h/zeros3_test.go; } > $d/ok_test.go
if grep -q '^	trimDays ' $2; then printf 'package main
import ("os"; "strconv")
func init() {
	for k, v := range map[string]*float64{"LAB_TRIM": &trimDays, "LAB_TRIMC": &trimContentDays, "LAB_REAL": &realizeDays} {
		if f, err := strconv.ParseFloat(os.Getenv(k), 64); err == nil { *v = f }
	}
	maintTrimOn = os.Getenv("LAB_TRIM") != "off"
}
' > $d/arms_test.go; fi
cd $d && go test -vet=off -tags df168lab -c -o $S/bin/lab-$1 .
