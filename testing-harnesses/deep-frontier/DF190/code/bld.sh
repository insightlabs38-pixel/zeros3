#!/bin/bash
# bld.sh NAME ZEROS3.GO: DF168's lifetime lab with arrivals over the wire, built against one engine source into $S/bin/lab-NAME (S: scratch directory).
# LAB_WIRE=1: the chunks of a release come through the native stream endpoint, compressed as `gocache` sends them, before its objects are
# written; LAB_WIRE=h does so for every second object, so that packs hold both kinds.
: ${S:?set S to a scratch directory}
set -e; d=$S/b/$1; rm -rf $d; mkdir -p $d $S/bin; h=$(cd $(dirname $0)/../../../.. && pwd)
cp $2 $d/zeros3.go; cp $h/go.mod $d/
python3 - $h/testing-harnesses/deep-frontier/DF168/code/zeros3_df168lab_test.go.txt $d/zeros3_df168lab_test.go <<'P'
import sys
s=open(sys.argv[1]).read(); at="				for _, o := range f.objs[j] {\n"
assert s.count(at)==1
s=s.replace(at,"				labWire(t, s, f.objs[j])\n"+at)
open(sys.argv[2],"w").write(s)
P
cat > $d/wire_test.go <<'G'
//go:build df168lab

package main

import (
	"context"
	"net/http/httptest"
	"os"
	"testing"
)

var labPeer *syncClientConfig

func labWire(t *testing.T, s *Store, objs []labObj) {
	mode := os.Getenv("LAB_WIRE")
	if mode == "" {
		return
	}
	if labPeer == nil {
		srv := NewServer(s, Credentials{AccessKeyID: "AKIALAB", SecretAccessKey: "lab"}, "us-east-1")
		ts := httptest.NewServer(srv)
		t.Cleanup(ts.Close)
		labPeer = &syncClientConfig{Endpoint: ts.URL, Bucket: "b", Key: "k", Creds: Credentials{AccessKeyID: "AKIALAB", SecretAccessKey: "lab"}, Region: "us-east-1"}
	}
	c := &gocacheClient{ctx: context.Background(), cfg: gocacheConfig{Peer: *labPeer, Mbit: 100}}
	seen := map[[32]byte]bool{}
	var all []buildChunkAt
	for i, o := range objs {
		if mode == "h" && i%2 == 1 {
			continue
		}
		b, err := os.ReadFile(o.path)
		mustOK(t, err)
		_, at := buildCut([32]byte{}, b, o.path)
		for _, x := range at {
			if !seen[x.sum] {
				seen[x.sum] = true
				all = append(all, x)
			}
		}
	}
	mustOK(t, c.sendAll(all))
}
G
{ printf 'package main
import ("bytes"; "testing")
func mustOK(t testing.TB, err error) { t.Helper(); if err != nil { t.Fatal(err) } }
'
  sed -n '/^func (s \*Store) PutObject(/,/^}/p; /^func (s \*Store) PutObjectChecked(/,/^}/p' $h/zeros3_test.go; } > $d/ok_test.go
cd $d && go test -vet=off -tags df168lab -c -o $S/bin/lab-$1 .
