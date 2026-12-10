#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
d=ma887/source/testing-harnesses
if [ -L "$d" ];then
 # Remove only this stage's link; leave the previous pinned bundle untouched.
 unlink "$d"
fi
mkdir -p "$d/z3/gitz3/testdata"
for f in sstz3 lz4z3;do
 [ -e "$d/z3/$f" ] || ln -s "$PWD/ma796/qual/testing-harnesses/z3/$f" "$d/z3/$f"
done
pin=3089901d308b78e293f0abfff2a24fd3626db12c
gitfile="$d/z3/gitz3/testdata/git-ofs.pack"
tar -xOf ma879/tmp/df64.tar.gz "zeros3-$pin/testing-harnesses/z3/gitz3/testdata/git-ofs.pack" >"$gitfile"
cmp "$gitfile" ma865/source/testing-harnesses/z3/gitz3/testdata/git-ofs.pack
sha256sum "$gitfile" >ma887/raw/short-fixture.txt
