#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOTOOLCHAIN=local GOPROXY=off GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
sed -n '/^package main$/,/^GO$/p' studies/4115/preflight.sh | sed '$d' | sed 's/"encoding\/binary";/"encoding\/binary";"encoding\/json";/' > "$w/preflight_test.go"
# reuse original actual typed raw/FASTA view controls and add repeated family.
sed -n '/^func TestCompositeViewPreflight4125/,/^GO$/p' studies/4125/preflight.sh | sed '$d' | sed '/ v.Close()/a\ req:=CompositeByteFamilyRequest{"manifest",mh,h,int64(len(expected)),lim}\n family,e:=s.FileTreeOpenCompositeByteFamily(ctx,"tree",1,root,[]CompositeByteFamilyRequest{req,req},CompositeByteFamilyLimits{Outputs:2,SourceReferences:4,OutputBytes:int64(len(expected))*2,RawVerifiedBytes:int64(len(literal))});if e!=nil{t.Fatal(e)}\n stats:=family.Stats();if stats.RawProofs!=1||stats.RawProofHits!=1||stats.RawProofBytes!=int64(len(literal)){t.Fatal(stats)}\n for i:=0;i<2;i++{q:=make([]byte,len(expected));n,e:=family.ReadAt(i,q,0);if n!=len(q)||e!=nil||!bytes.Equal(q,expected){t.Fatal("family",i,e)}};family.Close()\n bad:=req;bad.OutputSHA=[32]byte{2};if f,e:=s.FileTreeOpenCompositeByteFamily(ctx,"tree",1,root,[]CompositeByteFamilyRequest{req,bad},CompositeByteFamilyLimits{Outputs:2,SourceReferences:4,OutputBytes:int64(len(expected))*2,RawVerifiedBytes:int64(len(literal))});e==nil{f.Close();t.Fatal("bad output")}' >> "$w/preflight_test.go"
cp studies/4125/implementation.go.txt "$w/zeros3.go"
python studies/4175/materialize.py "$w/zeros3.go" preflight.patch
patch "$w/zeros3.go" < studies/4175/preflight.patch
# The snippet patch uses the same anchors but native.patch will be restored
# separately from exact parent before full native qualification.
cat studies/4114/implementation.go.txt studies/4115/implementation.go.txt studies/4119/implementation.go.txt "$w/zeros3.go" >> "$w/preflight_test.go"
set +e
go test -v "$w/preflight_test.go" -run '^TestCompositeViewPreflight4125$' >studies/4175/out/preflight.txt 2>studies/4175/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4175/out/preflight.exit;exit "$x"
